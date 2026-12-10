// Push notifications on this device. The browser subscribes to its push
// service, and that subscription is registered as a Matrix pusher on the
// account's homeserver, pointing at Hyggr's push gateway (server/internal/push).
// The homeserver decides what notifies (the account's push rules); the service
// worker shows it (public/push-sw.js).

import type { IPusherRequest } from 'matrix-js-sdk';
import { decodeBase64 } from 'matrix-js-sdk/lib/base64';
import { api } from './api.ts';
import { UserError } from './errors.ts';
import { getClient } from './matrix.svelte.ts';

/** The app_id of our pushers. Matches server/internal/push. */
const APP_ID = 'hyggr.web';

const supported =
	'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

const ios =
	/iPhone|iPad|iPod/.test(navigator.userAgent) ||
	// iPadOS asks for desktop sites, as a Mac with a touch screen.
	(/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1);

export const push = $state({
	/** This browser can get push notifications. */
	supported,
	/** On an iPhone or iPad, only Hyggr added to the Home Screen can get them. */
	needsInstall: !supported && ios,
	/** Push notifications are on for this account on this device. */
	on: false
});

// Goes up with each check and change, so a check that finishes later doesn't
// overwrite a newer answer.
let generation = 0;

/** Finds out whether push notifications are on here, for push.on. */
export async function checkPush(): Promise<void> {
	const at = ++generation;
	const on = supported && Notification.permission === 'granted' && (await hasPusher());
	if (at === generation) push.on = on;
}

/** Whether this account has a pusher for this device's subscription. */
async function hasPusher(): Promise<boolean> {
	const key = await currentPushkey();
	if (!key) return false;
	const { pushers } = await getClient().getPushers();
	return pushers.some((p) => p.app_id === APP_ID && p.pushkey === key);
}

async function currentSubscription(): Promise<PushSubscription | null> {
	const reg = await navigator.serviceWorker.getRegistration();
	return (await reg?.pushManager.getSubscription()) ?? null;
}

/** The pusher's pushkey for this device's subscription: the browser's public key. */
async function currentPushkey(): Promise<string | undefined> {
	return (await currentSubscription())?.toJSON().keys?.p256dh;
}

/** Turns push notifications on for this account on this device. */
export async function enablePush(): Promise<void> {
	generation++;
	const loading = api.config();
	loading.catch(() => {});
	// Asked before waiting on anything: Safari and Firefox only ask right after the tap.
	const permission = await Notification.requestPermission();
	if (permission === 'denied') {
		throw new UserError(
			"Notifications are blocked for Hyggr. Allow them in your browser's or phone's settings, then try again."
		);
	}
	if (permission !== 'granted') throw new UserError("Notifications weren't allowed.");
	const config = (await loading).push;

	const subscription = await subscribe(config.publicKey);
	const { endpoint, keys } = subscription.toJSON();
	if (!endpoint || !keys?.p256dh || !keys.auth) {
		throw new Error('The browser gave an incomplete push subscription.');
	}
	await getClient().setPusher({
		kind: 'http',
		app_id: APP_ID,
		pushkey: keys.p256dh,
		app_display_name: 'Hyggr',
		device_display_name: 'Web browser',
		lang: navigator.language || 'en',
		// The homeserver passes data, except url, on to the gateway.
		data: { url: config.gatewayUrl, endpoint, auth: keys.auth } as IPusherRequest['data'],
		// Another account that had push on in this browser stops getting them here.
		append: false
	});
	push.on = true;
}

/** Turns push notifications off on this device. */
export async function disablePush(): Promise<void> {
	const key = await currentPushkey();
	if (key) {
		// A null kind removes the pusher.
		await getClient().setPusher({
			kind: null,
			app_id: APP_ID,
			pushkey: key
		} as unknown as IPusherRequest);
	}
	// With the pusher gone, push is off here even if the browser can't unsubscribe.
	await forgetPushSubscription().catch(() => (push.on = false));
}

/**
 * Ends this device's push subscription, on signing out. The homeserver removes
 * the pusher itself when the device signs out.
 */
export async function forgetPushSubscription(): Promise<void> {
	if (!supported) return;
	generation++;
	await (await currentSubscription())?.unsubscribe();
	push.on = false;
}

/** Closes the notifications shown for an event, once it's opened. */
export async function closeNotifications(roomId: string): Promise<void> {
	if (!supported) return;
	const reg = await navigator.serviceWorker.getRegistration();
	if (!reg) return;
	const shown = await reg.getNotifications();
	for (const n of shown) if (n.tag === roomId) n.close();
	// Pushes only ever raise the app's badge, so it's cleared once nothing is left to read.
	if ('clearAppBadge' in navigator && shown.every((n) => n.tag === roomId)) {
		await navigator.clearAppBadge();
	}
}

/** This browser's push subscription for the server's public key, made if needed. */
async function subscribe(publicKey: string): Promise<PushSubscription> {
	const reg = await serviceWorker();
	const key = decodeBase64(publicKey);
	const existing = await reg.pushManager.getSubscription();
	if (existing) {
		// Made for another key (the server's changed): browsers allow one per site.
		const current = existing.options.applicationServerKey;
		if (current && sameBytes(new Uint8Array(current), key)) return existing;
		await existing.unsubscribe();
	}
	try {
		return await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
	} catch (e) {
		// The browser has no push service here: a private window, or one turned off.
		if (e instanceof DOMException) {
			throw new UserError(
				"This browser couldn't set up push notifications. Private windows can't get them, and some browsers need push turned on in their settings."
			);
		}
		throw e;
	}
}

/** The service worker's registration. There's none while developing with `vite`. */
async function serviceWorker(): Promise<ServiceWorkerRegistration> {
	if (!(await navigator.serviceWorker.getRegistration())) {
		throw new UserError(
			"Push notifications need the app's service worker, which isn't running. Reload the page and try again."
		);
	}
	return navigator.serviceWorker.ready;
}

function sameBytes(a: Uint8Array, b: Uint8Array): boolean {
	return a.length === b.length && a.every((v, i) => v === b[i]);
}
