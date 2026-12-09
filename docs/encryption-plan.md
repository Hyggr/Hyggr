# Encryption: reading earlier messages on a new device

Work in progress on the `encryption` branch. This file holds the plan and the
step-by-step instructions, so the work can continue on another computer.

## The problem

Each encrypted message is locked with a room key. When a message is sent, the
sender's client gives that key only to the devices that exist at that moment.
A device you sign in on later never got the keys for older messages, so they
show as "unable to decrypt".

## What we decided

- **Encrypted events need a real account.** No name-only accounts in an
  encrypted event. The join-by-link work (someone else) enforces this, so here
  we assume it's already done. Device 2 simply signs in with a password; the QR
  code or emojis only have to verify the device, not carry the sign-in.
- **Key backup on the user's own homeserver.** Each device uploads its room keys,
  encrypted with a backup key the server never sees. This fits Matrix's
  federated model: it's the same server that already stores the user's
  (encrypted) messages, and the server only ever holds ciphertext.
- **A new device gets the backup key through verification** with one of your
  other devices: first by comparing emojis, later by QR code. After that it
  downloads the keys from the backup, and the old messages decrypt.
- **A random recovery key** (not a passphrase someone chooses) for when you have
  no other device. A passphrase could be guessed offline by whoever runs the
  server.

## The steps

| Step | What | Status |
|---|---|---|
| 1 | Turn on key backup for each account | done |
| 2 | Emoji verification between your own devices | done |
| 3 | QR verification on top of step 2 | skipped for now |
| 4 | Recovery key ([recovery-key.md](recovery-key.md)) | done |

Steps 2 and 3 use the same `VerificationRequest`; QR is just another way to
finish it. Emoji comes first because it's simpler and needs no camera.

### Step 1 (done): key backup

`setUpKeyBackup` in `web/src/lib/matrix.svelte.ts` runs after
`setUpCrossSigning`:

- No backup yet (`getKeyBackupInfo()` returns `null`): make one with
  `resetKeyBackup()`, but only on a device with the cross-signing keys
  (`isCrossSigningReady()`).
- Backup exists: `checkKeyBackupAndEnable()` uses it if this device trusts it.
- **Never** make a new backup when one exists: a new, unverified device would
  replace the backup the other devices use.

Check in devtools → Network, filter `room_keys`: `GET .../room_keys/version`
returns 200, and sending a message in an encrypted event is followed by
`PUT .../room_keys/keys`.

### How the backup key reaches the new device

We don't send it ourselves. matrix-js-sdk's Rust crypto shares secrets between
your own verified devices: `resetKeyBackup` pushes the key to them
(`pushSecretToVerifiedDevices`), and a backup key received from another device
is picked up by `checkSecrets("m.megolm_backup.v1")`
(`src/rust-crypto/index.ts` in the SDK). **Tested with step 2:** after the
emoji verification the new device gets the backup key by itself, and the old
messages decrypt after a few seconds. No extra code needed.

---

## Step 2: emoji verification

Three parts: **2a** the logic in a new file, **2b** wiring it into
`matrix.svelte.ts`, **2c** the screen. Both devices run the same code; it works
out by itself whether this device is asking for approval or approving.

```
Device 2 (new)                               Device 1 (already verified)
──────────────                               ───────────────────────────
"Verify this device" → Verify
  requestOwnUserVerification()  ─────────►   "New sign-in. Approve?"
                                              request.accept()
  phase Ready: startVerification('m.sas.v1') ◄─
          both show the same 7 emojis (VerifierEvent.ShowSas)
  "They match" → sas.confirm()                "They match" → sas.confirm()
          phase Done on both sides
  ◄──────── device 1 sends the backup key by itself ────────
  earlier messages decrypt
```

### 2a. New file `web/src/lib/verification.svelte.ts`

```ts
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
 * Checks whether this device still needs verifying: it isn't verified, and
 * the account has another device that could do it.
 */
export async function checkThisDevice(c: MatrixClient) {
	const crypto = c.getCrypto();
	const deviceId = c.getDeviceId();
	if (!crypto || !deviceId) return;
	const userId = c.getSafeUserId();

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
	follow(await crypto.requestOwnUserVerification());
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
				void req.startVerification('m.sas.v1');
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
	// Resolves on Done, rejects on cancel: onChange already handles both.
	v.verify().catch(() => {});
}
```

Notes:

- **`.svelte.ts`:** `$state` only works in files with that ending (like
  `matrix.svelte.ts`). Components that read `verification.step` update by
  themselves.
- **The import path:** `CryptoEvent`, `VerificationPhase` and the rest aren't
  exported from `'matrix-js-sdk'` itself, so they come from `lib/crypto-api`.
  If `mise run check` complains about the path, look at this first.
- **`void`** marks a promise we deliberately don't wait for.
- **`starting`:** the Change event can fire several times while the phase is
  `Ready`. Without it the emoji comparison would start twice.
- **`hasOtherDevice`:** without it, someone with only this device would get a
  "Verify this device" prompt they can never complete. Step 4 covers that case.
- **Differences in the real file** from the code above (the first two were
  found while testing):
  - `runVerifier` also checks `v.getShowSasCallbacks()` right after adding the
    `ShowSas` listener. The emojis can be ready before the listener exists, and
    then the event never comes: both devices stayed on "waiting" forever.
  - `startVerification` gets a `.catch` that logs the error and cancels the
    request, instead of `void`. If it fails, both devices show "Verification
    stopped" instead of hanging.
  - `checkThisDevice` also requires `session.matrix?.hasPassword`, so guests
    never see the prompt.

### 2b. Wire it into `web/src/lib/matrix.svelte.ts`

**Import**, at the top below the existing imports:

```ts
import {
	checkThisDevice,
	listenForVerification,
	resetVerification
} from './verification.svelte.ts';
```

**Start listening:** in `start()`, right after

```ts
	await c.initRustCrypto({ cryptoDatabasePrefix: cryptoPrefix(s) });
	if (client !== c) return; // stop() was called while waiting
```

add

```ts
	listenForVerification(c);
```

After `initRustCrypto` (requests come from the crypto part), before
`startClient` (so a request in the first sync isn't missed).

**Check this device:** extend the chain at the end of `start()`:

```ts
	setUpCrossSigning(c)
		.then(() => setUpKeyBackup(c))
		.then(() => checkThisDevice(c))
		.catch((e) => console.warn('Could not set up encryption keys', e));
```

**Reset on sign-out:** in `stop()`, next to `matrix.events = [];` and the
other resets:

```ts
	resetVerification();
```

### 2c. The screen

#### New component `web/src/components/verifyDevice.svelte`

It only shows things and calls the functions it's given; it doesn't import the
logic. That way the design board can show every step without a Matrix client.

```svelte
<script lang="ts">
	import Button from './button.svelte';

	type Step = 'needed' | 'incoming' | 'waiting' | 'emoji' | 'done' | 'cancelled';

	let {
		step,
		emoji = [],
		onStart,
		onAccept,
		onConfirm,
		onReject,
		onCancel,
		onClose
	}: {
		/** "needed": this device isn't verified yet. The rest follow the verification. */
		step: Step;
		/** The 7 emojis to compare, as [emoji, name]. */
		emoji?: [string, string][];
		onStart?: () => void;
		onAccept?: () => void;
		onConfirm?: () => void;
		onReject?: () => void;
		onCancel?: () => void;
		onClose?: () => void;
	} = $props();
</script>

<section
	aria-live="polite"
	class="mx-4 mt-4 flex flex-col gap-3 rounded-md border border-default bg-surface p-4 text-primary"
>
	{#if step === 'needed'}
		<h2 class="text-h3">Verify this device</h2>
		<p class="text-body-sm text-secondary">
			To read encrypted messages from before you signed in here, approve this device from
			another phone or computer where you use Hyggr.
		</p>
		<div class="flex gap-2">
			<Button name="Verify" onClick={onStart} />
			<Button name="Later" variant="secondary" onClick={onClose} />
		</div>
	{:else if step === 'incoming'}
		<h2 class="text-h3">New sign-in</h2>
		<p class="text-body-sm text-secondary">
			Did you just sign in on another device? Approving it lets it read your encrypted
			messages.
		</p>
		<div class="flex gap-2">
			<Button name="Approve" onClick={onAccept} />
			<Button name="Not me" variant="secondary" onClick={onCancel} />
		</div>
	{:else if step === 'waiting'}
		<h2 class="text-h3">Waiting for your other device…</h2>
		<Button name="Cancel" variant="mutedLink" class="self-start" onClick={onCancel} />
	{:else if step === 'emoji'}
		<h2 class="text-h3">Compare the emojis</h2>
		<p class="text-body-sm text-secondary">
			Check that your other device shows the same emojis, in the same order.
		</p>
		<ol class="grid grid-cols-4 gap-2 sm:grid-cols-7">
			{#each emoji as [symbol, name] (name)}
				<li class="flex flex-col items-center gap-1">
					<span class="text-h1" aria-hidden="true">{symbol}</span>
					<span class="text-body-sm text-secondary">{name}</span>
				</li>
			{/each}
		</ol>
		<div class="flex gap-2">
			<Button name="They match" onClick={onConfirm} />
			<Button name="They don't match" variant="secondary" onClick={onReject} />
		</div>
	{:else if step === 'done'}
		<h2 class="text-h3">Device verified</h2>
		<p class="text-body-sm text-secondary">
			Earlier messages show up on the new device in a moment.
		</p>
		<Button name="Close" variant="secondary" class="self-start" onClick={onClose} />
	{:else if step === 'cancelled'}
		<h2 class="text-h3">Verification stopped</h2>
		<p class="text-body-sm text-secondary">Nothing was changed. You can try again.</p>
		<Button name="Close" variant="secondary" class="self-start" onClick={onClose} />
	{/if}
</section>
```

- Only token classes (`bg-surface`, `text-secondary`, `rounded-md`, `text-h3`)
  and `Button` instead of raw `<button>`s, as `AGENTS.md` asks.
- The emoji grid has 4 columns on a phone and all 7 in a row from `sm` up.
  Check on the board at phone width that the names fit.
- `[symbol, name]` is the same shape as the SDK's `EmojiMapping`, so
  `verification.emoji` can be passed straight in.

#### Show it in `web/src/App.svelte`

In the `<script>`:

```ts
	import VerifyDevice from './components/verifyDevice.svelte';
	import {
		verification,
		requestVerification,
		acceptVerification,
		confirmEmoji,
		rejectEmoji,
		cancelVerification,
		close
	} from './lib/verification.svelte.ts';

	// "Verify this device" when nothing else is going on.
	const verifyStep = $derived(
		verification.step === 'idle' && verification.needed ? 'needed' : verification.step
	);
```

In the markup, at the top inside `<main class="bg-canvas">`:

```svelte
	{#if verifyStep !== 'idle'}
		<VerifyDevice
			step={verifyStep}
			emoji={verification.emoji}
			onStart={requestVerification}
			onAccept={acceptVerification}
			onConfirm={confirmEmoji}
			onReject={rejectEmoji}
			onCancel={cancelVerification}
			onClose={close}
		/>
	{/if}
```

In `App.svelte` it shows on every page: an approval request can come in at any
time.

#### Design board (required by `AGENTS.md`)

In `web/src/design/Board.svelte`:

1. Import it next to the others:
   `import VerifyDevice from '../components/verifyDevice.svelte';`
2. Add `'verifyDevice'` to the `SHOWN` list (alphabetical).
3. Add a sample next to the checkbox one, the same way:

```svelte
		{#snippet verifyDevices()}
			<VerifyDevice step="needed" />
			<VerifyDevice step="incoming" />
			<VerifyDevice step="waiting" />
			<VerifyDevice
				step="emoji"
				emoji={[
					['🐶', 'Dog'],
					['🔑', 'Key'],
					['🌲', 'Tree'],
					['🎸', 'Guitar'],
					['🚀', 'Rocket'],
					['☂️', 'Umbrella'],
					['🍕', 'Pizza']
				]}
			/>
			<VerifyDevice step="done" />
			<VerifyDevice step="cancelled" />
		{/snippet}
		{@render component('verifyDevice', '', verifyDevices)}
```

### Testing step 2

Use two different browsers (e.g. Chrome and Firefox, or Chrome plus an
incognito window). Each counts as its own device.

1. **Browser A:** sign in with a password account, open an encrypted event,
   send a few messages.
2. **Browser B:** sign in with the same account. Open the event: the old
   messages show as unable to decrypt, and "Verify this device" is at the top.
3. **B:** press **Verify**. **A** shows "New sign-in": press **Approve**.
4. Both show the same 7 emojis. Press **They match** on both.
5. Both show "Device verified". After a few seconds the old messages in **B**
   decrypt.
6. Also try **They don't match** and **Not me**: both should end in
   "Verification stopped" on both devices.

If step 5 says "Device verified" but the old messages stay locked, the
backup-key handover didn't happen by itself. Then we need to load the backup
key ourselves after `Done`. Look at browser B's console first.

Then run `mise run check`, and `mise run design` to see the component in both
themes at phone width.

---

## Later

- **Step 3, QR:** on the same `VerificationRequest`. One device shows
  `request.generateQRCode()` as a QR code, the other scans it and calls
  `request.scanQRCode(bytes)`. The device whose code was scanned confirms
  through `VerifierEvent.ShowReciprocateQr`. Needs a QR drawing library and
  camera access. Keep emoji as the fallback (no camera, two laptops).
- **Step 4, recovery key:** `bootstrapSecretStorage` with a random key from
  `createRecoveryKeyFromPassphrase()` (without a passphrase), shown to the user
  once to save. A device with no other device to verify from enters it to get
  the backup key.
