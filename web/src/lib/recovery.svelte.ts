// The recovery key: for a new device when you have no other device to verify it
// from. The account's secrets (the cross-signing keys and the key backup's key)
// are kept on your homeserver in Secret Storage, encrypted with the recovery
// key, so the server only ever holds ciphertext. A device that has the secrets
// saves them there once you've written the key down; a new device enters the
// key to get them back. Both happen on the Account page. See
// docs/recovery-key.md.

import { ClientEvent, type MatrixClient } from 'matrix-js-sdk';
import {
	CryptoEvent,
	decodeRecoveryKey,
	type CryptoCallbacks,
	type GeneratedSecretStorageKey
} from 'matrix-js-sdk/lib/crypto-api/index.js';
import { errorMessage, UserError } from './errors.ts';
import { session } from './session.svelte.ts';
import { markVerified } from './verification.svelte.ts';

export type RecoveryStep =
	| 'idle' // nothing going on
	| 'show' // a new key is shown, to write down
	| 'saving'
	| 'saved'
	| 'enter' // a new device: type in the recovery key
	| 'restoring'
	| 'restored';

export const recovery = $state<{
	step: RecoveryStep;
	/** The new recovery key, while step is "show". Shown once and never stored. */
	key: string;
	/** What went wrong, shown under "enter" or "show". */
	error: string;
	/** Secret Storage holds the account's secrets: a recovery key is saved. */
	saved: boolean;
	/** This device has the account's secrets, so it can save a (new) recovery key. */
	canCreate: boolean;
}>({ step: 'idle', key: '', error: '', saved: false, canCreate: false });

/** No recovery key yet, and this device could make one: shown as a dot on the account button. */
export const recoveryNeeded = () => recovery.canCreate && !recovery.saved;

let client: MatrixClient | null = null;
let generated: GeneratedSecretStorageKey | null = null;

// The secret storage key the SDK may use right now. It only exists while a
// recovery key is being saved or entered, and is forgotten right after.
let inHand: { keyId: string; key: Uint8Array<ArrayBuffer> } | null = null;

/**
 * Passed to createClient. The SDK doesn't take the recovery key as an argument:
 * whenever it reads or writes Secret Storage it asks these callbacks for it.
 */
export const secretStorageCallbacks: CryptoCallbacks = {
	getSecretStorageKey: async ({ keys }) =>
		inHand && keys[inHand.keyId] ? [inHand.keyId, inHand.key] : null,
	// Called by bootstrapSecretStorage once the new key has an ID.
	cacheSecretStorageKey: (keyId, _info, key) => {
		inHand = { keyId, key };
	}
};

/**
 * Works out whether a recovery key is saved and whether this device could save
 * one. Called when the client starts, after the key backup is set up; checks
 * again by itself when the account data or this device's keys change.
 */
export async function checkRecovery(c: MatrixClient) {
	if (client !== c) {
		client = c;
		// The account data that says a recovery key exists can arrive a few syncs
		// after the first one, and a device that was just verified gets the
		// account's keys a moment later: check again when either happens.
		c.on(ClientEvent.AccountData, (ev) => {
			if (client === c && SECRET_STORAGE_DATA.test(ev.getType())) void checkRecovery(c);
		});
		c.on(CryptoEvent.KeysChanged, () => {
			if (client === c) void checkRecovery(c);
		});
		c.on(CryptoEvent.KeyBackupDecryptionKeyCached, () => {
			if (client === c) void checkRecovery(c);
		});
	}
	const crypto = c.getCrypto();
	// Guests are never in encrypted events, so they don't need one.
	if (!crypto || !session.matrix?.hasPassword) return;
	const check = ++checkCount;
	const saved = await crypto.isSecretStorageReady();
	// Only a device with the cross-signing keys can put them in Secret Storage.
	// The SDK leaves the backup key out if this device doesn't have it, and a
	// recovery key without it can't decrypt earlier messages.
	const canCreate =
		(await crypto.isCrossSigningReady()) &&
		(!(await crypto.getKeyBackupInfo()) || (await crypto.getSessionBackupPrivateKey()) !== null);
	// An older check that finishes late doesn't overwrite a newer one.
	if (client !== c || check !== checkCount) return;
	recovery.saved = saved;
	recovery.canCreate = canCreate;
}

// Account data that Secret Storage is made of.
const SECRET_STORAGE_DATA = /^m\.(secret_storage|cross_signing|megolm_backup)\./;
let checkCount = 0;

/**
 * "Create recovery key" or "Make a new recovery key": makes a random key and
 * shows it. Nothing is saved yet, so until then the old key keeps working.
 */
export async function createRecoveryKey() {
	const crypto = client?.getCrypto();
	if (!crypto) return;
	recovery.error = '';
	// No passphrase: a random key can't be guessed by whoever runs the server.
	generated = await crypto.createRecoveryKeyFromPassphrase();
	recovery.key = generated.encodedPrivateKey ?? '';
	recovery.step = 'show';
}

/** "I've saved it": encrypts the secrets with the key and uploads them. */
export async function saveRecoveryKey() {
	const c = client;
	const crypto = c?.getCrypto();
	const key = generated;
	if (!crypto || !key) return;
	recovery.step = 'saving';
	recovery.error = '';
	try {
		// Always a new Secret Storage key: the old recovery key stops working.
		await crypto.bootstrapSecretStorage({
			createSecretStorageKey: async () => key,
			setupNewSecretStorage: true
		});
		if (client !== c) return;
		generated = null;
		recovery.key = '';
		recovery.saved = true;
		recovery.step = 'saved';
	} catch (e) {
		console.error('Could not save the recovery key', e);
		if (client !== c) return;
		recovery.error = 'Could not save the recovery key. Try again.';
		recovery.step = 'show';
	} finally {
		inHand = null;
	}
}

/** "Use recovery key" on a new device. */
export function enterRecoveryKey() {
	recovery.error = '';
	recovery.step = 'enter';
}

/**
 * Restores this device from the recovery key: takes the cross-signing keys out
 * of Secret Storage (this device becomes verified) and the backup key (earlier
 * messages decrypt).
 */
export async function restoreWithRecoveryKey(text: string) {
	const c = client;
	const crypto = c?.getCrypto();
	if (!c || !crypto) return;
	recovery.error = '';

	let key: Uint8Array<ArrayBuffer>;
	try {
		key = decodeRecoveryKey(text);
	} catch {
		recovery.error = "That isn't a recovery key. Check it for typos.";
		return;
	}

	recovery.step = 'restoring';
	try {
		const found = await c.secretStorage.getKey();
		if (!found) throw new UserError('This account has no recovery key.');
		const [keyId, info] = found;
		if (!(await c.secretStorage.checkKey(key, info))) {
			throw new UserError("That recovery key isn't right.");
		}
		// bootstrapCrossSigning makes new cross-signing keys when it finds none,
		// which would replace the account's identity. Make sure they're there,
		// and refuse to upload keys just in case.
		if (!(await c.secretStorage.isStored('m.cross_signing.master'))) {
			throw new UserError('Nothing is saved with this recovery key.');
		}
		inHand = { keyId, key };
		await crypto.bootstrapCrossSigning({
			authUploadDeviceSigningKeys: async () => {
				throw new Error('Refusing to replace the cross-signing keys');
			}
		});
		if (await c.secretStorage.isStored('m.megolm_backup.v1')) {
			await crypto.loadSessionBackupPrivateKeyFromSecretStorage();
			await crypto.checkKeyBackupAndEnable();
			// Downloads all keys, so earlier messages decrypt without waiting.
			void crypto.restoreKeyBackup().catch((e) => console.warn('Could not restore the backup', e));
		}
		if (client !== c) return;
		markVerified();
		recovery.step = 'restored';
		void checkRecovery(c);
	} catch (e) {
		if (client !== c) return;
		// Our own messages as they are; anything else becomes a plain message.
		recovery.error = errorMessage(e);
		recovery.step = 'enter';
	} finally {
		inHand = null;
	}
}

/** "Close", "Cancel": back to the status on the Account page. */
export function closeRecovery() {
	generated = null;
	recovery.step = 'idle';
	recovery.key = '';
	recovery.error = '';
}

/** Forgets everything. Called on sign-out. */
export function resetRecovery() {
	client = null;
	inHand = null;
	closeRecovery();
	recovery.saved = false;
	recovery.canCreate = false;
}
