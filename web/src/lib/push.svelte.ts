// Push notifications on this device. The browser subscribes to its push
// service, and that subscription is registered as a Matrix pusher on the
// account's homeserver, pointing at Hyggr's push gateway (server/internal/push).
// The homeserver decides what notifies (the account's push rules); the service
// worker shows it (public/push-sw.js).

import type { IPusherRequest } from 'matrix-js-sdk';
import { api, type InstanceConfig } from './api.ts';
import { UserError } from './errors.ts';
import { getClient } from './matrix.svelte.ts';

type PushConfig = NonNullable<InstanceConfig['push']>;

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

/** Finds out whether push notifications are on here, for push.on. */
export async function checkPush(): Promise<void> {
	push.on = supported && Notification.permission === 'granted' && (await registeredKey()) !== null;
}

/** The pushkey of this device's pusher, if this account has one. */
async function registeredKey(): Promise<string | null> {
	const reg = await navigator.serviceWorker.getRegistration();
	const key = (await reg?.pushManager.getSubscription())?.toJSON().keys?.p256dh;
	if (!key) return null;
	const { pushers } = await getClient().getPushers();
	return pushers.some((p) => p.pushkey === key) ? key : null;
}

/** Turns push notifications on for this account on this device. */
export async function enablePush(): Promise<void> {
	// Asked first: Safari and Firefox only ask right after the tap, not after a request.
	const permission = await Notification.requestPermission();
	if (permission === 'denied') {
		throw new UserError(
			"Notifications are blocked for Hyggr. Allow them in your browser's or phone's settings, then try again."
		);
	}
	if (permission !== 'granted') throw new UserError("Notifications weren't allowed.");
	const config = (await api.config()).push;
	if (!config) throw new UserError("This Hyggr server doesn't send push notifications.");

	const subscription = await subscribe(config);
	const { endpoint, keys } = subscription.toJSON();
	if (!endpoint || !keys?.p256dh || !keys.auth) {
		throw new Error('The browser gave an incomplete push subscription.');
	}
	await getClient().setPusher({
		kind: 'http',
		app_id: config.appId,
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
	const reg = await navigator.serviceWorker.getRegistration();
	const subscription = await reg?.pushManager.getSubscription();
	const config = (await api.config()).push;
	const key = subscription?.toJSON().keys?.p256dh;
	if (key && config) {
		// A null kind removes the pusher.
		await getClient().setPusher({
			kind: null,
			app_id: config.appId,
			pushkey: key
		} as unknown as IPusherRequest);
	}
	await subscription?.unsubscribe();
	push.on = false;
}

/**
 * Ends this device's push subscription, on signing out. The homeserver removes
 * the pusher itself when the device signs out.
 */
export async function forgetPushSubscription(): Promise<void> {
	if (!supported) return;
	const reg = await navigator.serviceWorker.getRegistration();
	await (await reg?.pushManager.getSubscription())?.unsubscribe();
	push.on = false;
}

/** Closes the notifications shown for an event, once it's opened. */
export async function closeNotifications(roomId: string): Promise<void> {
	if (!supported) return;
	const reg = await navigator.serviceWorker.getRegistration();
	if (!reg) return;
	for (const n of await reg.getNotifications({ tag: roomId })) n.close();
	// Pushes only ever raise the app's badge, so it's cleared once nothing is left to read.
	if ('clearAppBadge' in navigator && (await reg.getNotifications()).length === 0) {
		await navigator.clearAppBadge();
	}
}

/** This browser's push subscription for config's key, made if needed. */
async function subscribe(config: PushConfig): Promise<PushSubscription> {
	const reg = await serviceWorker();
	const key = base64UrlToBytes(config.publicKey);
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

function base64UrlToBytes(s: string): Uint8Array<ArrayBuffer> {
	const raw = atob(s.replaceAll('-', '+').replaceAll('_', '/'));
	return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

function sameBytes(a: Uint8Array, b: Uint8Array): boolean {
	return a.length === b.length && a.every((v, i) => v === b[i]);
}
