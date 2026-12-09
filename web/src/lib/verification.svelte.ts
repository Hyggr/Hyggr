// Verifying your own devices: a new device is approved from one you already
// use, by comparing emojis on both screens. Afterwards the new device gets the
// key backup's key from the other one, so it can read earlier encrypted
// messages too (see setUpKeyBackup in matrix.svelte.ts).

import { ClientEvent, type MatrixClient } from 'matrix-js-sdk';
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
	/** This device is verified (signed with the account's cross-signing key). */
	verified: boolean;
	/**
	 * This device isn't verified yet, and you have another device to verify it
	 * from or a recovery key: shown as a dot on the account button.
	 */
	needed: boolean;
	/** The account has another device that could approve this one. */
	hasOtherDevice: boolean;
	/** The account has a recovery key (see recovery.svelte.ts). */
	canRecover: boolean;
	/**
	 * This device asked to be verified. Its steps show on the Account page,
	 * where it was started; the other device's show as a floating card.
	 */
	initiatedByMe: boolean;
}>({
	step: 'idle',
	emoji: [],
	verified: false,
	needed: false,
	hasOtherDevice: false,
	canRecover: false,
	initiatedByMe: false
});

let client: MatrixClient | null = null;
let request: VerificationRequest | null = null;
let verifier: Verifier | null = null;
let sas: ShowSasCallbacks | null = null;
let starting = false;
let waitTimer: ReturnType<typeof setTimeout> | undefined;

// How long "Waiting for your other device…" may last before the verification
// is stopped. A message between the devices can get lost (e.g. a device that
// didn't know the other one's keys yet ignores its request), and then nothing
// else would ever end the wait.
const WAIT_MS = 2 * 60 * 1000;

/** Sets the step, and stops the verification if it stays on "waiting" too long. */
function setStep(step: VerificationStep) {
	if (step !== 'waiting' || verification.step !== 'waiting') {
		clearTimeout(waitTimer);
		if (step === 'waiting') waitTimer = setTimeout(waitedTooLong, WAIT_MS);
	}
	verification.step = step;
}

function waitedTooLong() {
	if (verification.step !== 'waiting') return;
	const req = request;
	// Cancelling normally ends in phase Cancelled, which shows "Verification
	// stopped". If that doesn't come, show it anyway.
	const stopped = () => {
		if (request !== req || verification.step !== 'waiting') return;
		request = verifier = sas = null;
		setStep('cancelled');
	};
	if (req) void req.cancel().finally(stopped);
	else stopped();
}

/** Listens for your other devices asking to be verified. Called when the client starts. */
export function listenForVerification(c: MatrixClient) {
	client = c;
	c.on(CryptoEvent.VerificationRequestReceived, (req) => {
		if (client !== c) return;
		// Only your own devices. Verifying other people isn't part of Hyggr.
		if (!req.isSelfVerification) return;
		if (request) {
			// While comparing emojis, a new request is turned down.
			if (request.phase === VerificationPhase.Started) {
				void req.cancel();
				return;
			}
			// Otherwise the new one replaces the old one: someone pressed "Verify"
			// again, so the old request is finished ("Device verified" not closed
			// yet) or will never be answered (the other device reloaded).
			const old = request;
			forget();
			if (old.pending) void old.cancel();
		}
		follow(req);
	});
	// Whether the account has a recovery key is account data, which can arrive
	// a few syncs after the first one: check this device again when it does.
	c.on(ClientEvent.AccountData, (ev) => {
		if (client === c && !verification.canRecover && ev.getType() === 'm.cross_signing.master') {
			void checkThisDevice(c);
		}
	});
	// This device's trust can change from elsewhere too (e.g. the account's
	// cross-signing keys arrive, or are replaced).
	c.on(CryptoEvent.KeysChanged, () => {
		if (client === c) void checkThisDevice(c);
	});
	// Our own device list was fetched again, e.g. with this device's new
	// signature after a verification.
	c.on(CryptoEvent.DevicesUpdated, (users) => {
		if (client === c && users.includes(c.getSafeUserId())) void checkThisDevice(c);
	});
}

// Counts the checks of this device, so an older one that finishes late (e.g.
// started just before a verification ended) doesn't overwrite a newer result.
let checkCount = 0;

/** This device was just verified (emojis or recovery key). */
export function markVerified() {
	checkCount++; // a check still running started before this
	verification.verified = true;
	verification.needed = false;
}

/** Forgets everything. Called on sign-out. */
export function resetVerification() {
	client = null;
	forget();
	verification.verified = false;
	verification.needed = false;
	verification.hasOtherDevice = false;
	verification.canRecover = false;
}

/** Stops following the current request, and goes back to "idle". */
function forget() {
	request = verifier = sas = null;
	starting = false;
	setStep('idle');
	verification.emoji = [];
	verification.initiatedByMe = false;
}

/**
 * Checks whether this device is verified, and whether it still needs to be: an
 * account with a password (guests are never in encrypted events), this device
 * isn't verified, and the account has another device that could do it or a
 * recovery key.
 */
export async function checkThisDevice(c: MatrixClient) {
	const crypto = c.getCrypto();
	const deviceId = c.getDeviceId();
	if (!crypto || !deviceId) return;
	const userId = c.getSafeUserId();
	if (!session.matrix?.hasPassword) {
		verification.needed = false;
		return;
	}
	const check = ++checkCount;

	const status = await crypto.getDeviceVerificationStatus(userId, deviceId);
	const devices = await crypto.getUserDeviceInfo([userId]);
	// A recovery key only helps if the cross-signing keys are saved with it.
	const canRecover = await c.secretStorage.isStored('m.cross_signing.master').then(
		(stored) => !!stored,
		() => false
	);
	if (client !== c || check !== checkCount) return;
	verification.verified = !!status?.crossSigningVerified;
	verification.hasOtherDevice = (devices.get(userId)?.size ?? 0) > 1;
	verification.canRecover = canRecover;
	verification.needed = !verification.verified && (verification.hasOtherDevice || canRecover);
}

/** On a new device: asks your other devices to approve this one. */
export async function requestVerification() {
	const crypto = client?.getCrypto();
	if (!crypto || request) return;
	verification.initiatedByMe = true;
	setStep('waiting');
	let req: VerificationRequest;
	try {
		req = await crypto.requestOwnUserVerification();
	} catch (e) {
		console.error('Could not ask your other devices', e);
		setStep('cancelled');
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
	setStep('waiting'); // until the other device confirms too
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

/** Hides the "done" or "cancelled" message. */
export function close() {
	forget();
}

// Follows one request through its phases. Both devices end up here.
function follow(req: VerificationRequest) {
	request = req;
	verification.initiatedByMe = req.initiatedByMe;
	req.on(VerificationRequestEvent.Change, () => onChange(req));
	onChange(req);
}

function onChange(req: VerificationRequest) {
	if (request !== req) return; // an old request

	switch (req.phase) {
		case VerificationPhase.Requested:
			setStep(req.initiatedByMe ? 'waiting' : 'incoming');
			break;
		case VerificationPhase.Ready:
			setStep('waiting');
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
			setStep('done');
			// The device that asked is now verified; the one that approved already was.
			if (req.initiatedByMe) markVerified();
			break;
		case VerificationPhase.Cancelled:
			// "incoming" cancelled usually means another of your devices said yes
			// first. Nothing to tell the user then.
			if (verification.step === 'incoming') close();
			else setStep('cancelled');
			request = verifier = sas = null;
			break;
	}
}

function runVerifier(v: Verifier) {
	verifier = v;
	v.on(VerifierEvent.ShowSas, (callbacks) => {
		sas = callbacks;
		verification.emoji = callbacks.sas.emoji ?? [];
		setStep('emoji');
	});
	// The emojis may already be known before the listener above was added.
	const ready = v.getShowSasCallbacks();
	if (ready) {
		sas = ready;
		verification.emoji = ready.sas.emoji ?? [];
		setStep('emoji');
	}
	// Resolves on Done, rejects on cancel: onChange already handles both.
	v.verify().catch(() => {});
}
