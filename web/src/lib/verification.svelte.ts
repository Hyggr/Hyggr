// Verifying your own devices: a new device is approved from one you already
// use, by comparing emojis on both screens. Afterwards the new device gets the
// key backup's key from the other one, so it can read earlier encrypted
// messages too (see setUpKeyBackup in matrix.svelte.ts).

import type { MatrixClient } from 'matrix-js-sdk';
import {
	CryptoEvent,
	VerificationPhase,
	VerificationRequestEvent,
	VerifierEvent,
	type EmojiMapping,
	type ShowSasCallbacks,
	type VerificationRequest,
	type Verifier
} from 'matrix-js-sdk/lib/crypto-api/index.js';
import { session } from './session.svelte.ts';

export type VerificationStep =
	| 'idle' // nothing going on
	| 'incoming' // another of your devices asks to be approved
	| 'waiting' // waiting for the other device
	| 'emoji' // compare the emojis
	| 'done'
	| 'cancelled';

export const verification = $state<{
	step: VerificationStep;
	/** The 7 emojis to compare, while step is "emoji". */
	emoji: EmojiMapping[];
	/** This device isn't verified yet, and you have another device to verify it from. */
	needed: boolean;
}>({ step: 'idle', emoji: [], needed: false });

let client: MatrixClient | null = null;
let request: VerificationRequest | null = null;
let verifier: Verifier | null = null;
let sas: ShowSasCallbacks | null = null;
let starting = false;

// "Later" hides "Verify this device" for a week on this browser, per account.
const LATER_MS = 7 * 24 * 60 * 60 * 1000;
const laterKey = (userId: string) => `hyggr.verifyLater:${userId}`;

/** Whether "Later" was pressed for this account less than a week ago. */
function askedLater(userId: string): boolean {
	try {
		const age = Date.now() - Number(localStorage.getItem(laterKey(userId)));
		// A time in the future (the clock was turned back) doesn't count.
		return age >= 0 && age < LATER_MS;
	} catch {
		return false;
	}
}

/** Listens for your other devices asking to be verified. Called when the client starts. */
export function listenForVerification(c: MatrixClient) {
	client = c;
	c.on(CryptoEvent.VerificationRequestReceived, (req) => {
		if (client !== c) return;
		// Only your own devices. Verifying other people isn't part of Hyggr.
		if (!req.isSelfVerification) return;
		// Already busy with one: turn the new one down.
		if (request) {
			void req.cancel();
			return;
		}
		follow(req);
	});
}

/** Forgets everything. Called on sign-out. */
export function resetVerification() {
	client = null;
	request = verifier = sas = null;
	starting = false;
	verification.step = 'idle';
	verification.emoji = [];
	verification.needed = false;
}

/**
 * Checks whether this device still needs verifying: an account with a password
 * (guests are never in encrypted events), this device isn't verified, and the
 * account has another device that could do it.
 */
export async function checkThisDevice(c: MatrixClient) {
	const crypto = c.getCrypto();
	const deviceId = c.getDeviceId();
	if (!crypto || !deviceId) return;
	const userId = c.getSafeUserId();
	// Guests are never asked, and "Later" waits a week: no need to look further.
	if (!session.matrix?.hasPassword || askedLater(userId)) {
		verification.needed = false;
		return;
	}

	const status = await crypto.getDeviceVerificationStatus(userId, deviceId);
	const devices = await crypto.getUserDeviceInfo([userId]);
	if (client !== c) return;
	const hasOtherDevice = (devices.get(userId)?.size ?? 0) > 1;
	verification.needed = !status?.crossSigningVerified && hasOtherDevice;
}

/** On a new device: asks your other devices to approve this one. */
export async function requestVerification() {
	const crypto = client?.getCrypto();
	if (!crypto || request) return;
	verification.step = 'waiting';
	let req: VerificationRequest;
	try {
		req = await crypto.requestOwnUserVerification();
	} catch (e) {
		console.error('Could not ask your other devices', e);
		verification.step = 'cancelled';
		return;
	}
	// Cancelled while asking, or another request came in meanwhile.
	if (verification.step !== 'waiting' || request) {
		void req.cancel();
		return;
	}
	follow(req);
}

/** On the old device: "Approve". */
export async function acceptVerification() {
	await request?.accept();
}

/** Both devices: the emojis match. */
export async function confirmEmoji() {
	verification.step = 'waiting'; // until the other device confirms too
	await sas?.confirm();
}

/** Both devices: the emojis don't match. Stops the verification. */
export function rejectEmoji() {
	sas?.mismatch();
}

/** Stops the verification at any step ("Not me", "Cancel"). */
export function cancelVerification() {
	if (request) void request.cancel();
	else close();
}

/** "Later" on "Verify this device": hides it, and it isn't asked again for a week. */
export function later() {
	verification.needed = false;
	if (!client) return;
	try {
		localStorage.setItem(laterKey(client.getSafeUserId()), String(Date.now()));
	} catch {
		// Without storage it's only hidden until the next reload.
	}
}

/** Hides the "done" or "cancelled" message, or "Verify this device" for now. */
export function close() {
	if (verification.step === 'idle') verification.needed = false;
	request = verifier = sas = null;
	starting = false;
	verification.step = 'idle';
	verification.emoji = [];
}

// Follows one request through its phases. Both devices end up here.
function follow(req: VerificationRequest) {
	request = req;
	req.on(VerificationRequestEvent.Change, () => onChange(req));
	onChange(req);
}

function onChange(req: VerificationRequest) {
	if (request !== req) return; // an old request

	switch (req.phase) {
		case VerificationPhase.Requested:
			verification.step = req.initiatedByMe ? 'waiting' : 'incoming';
			break;
		case VerificationPhase.Ready:
			verification.step = 'waiting';
			// Both sides have agreed. The side that asked starts the emoji
			// comparison, once.
			if (req.initiatedByMe && !starting) {
				starting = true;
				req.startVerification('m.sas.v1').catch((e) => {
					console.error('Could not start the emoji comparison', e);
					starting = false;
					void req.cancel();
				});
			}
			break;
		case VerificationPhase.Started:
			// The verifier appears on both sides once it starts.
			if (req.verifier && req.verifier !== verifier) runVerifier(req.verifier);
			break;
		case VerificationPhase.Done:
			verification.step = 'done';
			verification.needed = false;
			break;
		case VerificationPhase.Cancelled:
			// "incoming" cancelled usually means another of your devices said yes
			// first. Nothing to tell the user then.
			if (verification.step === 'incoming') close();
			else verification.step = 'cancelled';
			request = verifier = sas = null;
			break;
	}
}

function runVerifier(v: Verifier) {
	verifier = v;
	v.on(VerifierEvent.ShowSas, (callbacks) => {
		sas = callbacks;
		verification.emoji = callbacks.sas.emoji ?? [];
		verification.step = 'emoji';
	});
	// The emojis may already be known before the listener above was added.
	const ready = v.getShowSasCallbacks();
	if (ready) {
		sas = ready;
		verification.emoji = ready.sas.emoji ?? [];
		verification.step = 'emoji';
	}
	// Resolves on Done, rejects on cancel: onChange already handles both.
	v.verify().catch(() => {});
}
