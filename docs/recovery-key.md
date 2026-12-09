# The recovery key

Step 4 of [encryption-plan.md](encryption-plan.md). With the emoji
verification (step 2) a new device gets the account's keys from one of your
other devices. The recovery key is for when you have no other device: lost
phone, only one device, everything signed out.

## What it protects

The account has two secrets that ordinary devices don't automatically have:

| Secret | What it does |
|---|---|
| **Cross-signing keys** | Make a device "verified", and let it approve other devices. |
| **Backup key** | Unlocks the key backup on the homeserver (step 1), so earlier messages can be decrypted. |

## How it works

Matrix has a standard place for these, **Secret Storage** (often written "4S").
The secrets are encrypted with the recovery key and stored on your homeserver as
account data. The server only ever holds ciphertext, the same as with the key
backup. Whoever has the recovery key can download and unlock them.

```
Device A (has the secrets)                       Homeserver
──────────────────────────                       ──────────
"Save a recovery key" → Create
  createRecoveryKeyFromPassphrase()
  shows the key once: "EsUA rDYz 9aGz …"
"I've saved it"
  bootstrapSecretStorage()
    encrypts cross-signing keys + backup key ──►  account data (ciphertext)

Device B (new, no other device needed)
──────────────────────────────────────
"Verify this device" → "Use recovery key", types it in
  decodeRecoveryKey()      the text → 32 bytes
  secretStorage.checkKey()  right key? (checked against the key's MAC)
  bootstrapCrossSigning()   ◄── takes the cross-signing keys out → B is verified
  loadSessionBackupPrivateKeyFromSecretStorage()
                            ◄── takes the backup key out
  checkKeyBackupAndEnable() + restoreKeyBackup()
                            ◄── downloads the room keys → old messages decrypt
```

### Why a random key and not a passphrase

The encrypted secrets lie on the server. Whoever runs it could try passphrases
offline as fast as their computers allow, and people's passphrases are easy to
guess. `createRecoveryKeyFromPassphrase()` **without** a passphrase makes a
random 256-bit key, which can't be guessed.

### How the SDK gets the key: a callback

The SDK doesn't take the recovery key as an argument. Whenever it reads or
writes Secret Storage, it calls `cryptoCallbacks.getSecretStorageKey`, which we
pass to `createClient`. Our callback returns the key that is "in hand" at that
moment (`inHand` in `recovery.svelte.ts`). It's only set while a key is being
saved or entered, and cleared right after (`finally { inHand = null }`). So the
key is never kept in memory longer than needed, and never stored.

When a key is **created**, `bootstrapSecretStorage` reports the new key and its
ID through the second callback, `cacheSecretStorageKey`. That's how `inHand`
gets filled before the secrets are written.

## What you see

Everything is under **Account → Encryption**. Nothing pops up by itself. When
there's something to do, the account button in the header gets a small dot
(`verification.needed` or `recoveryNeeded()`): this device isn't verified yet,
or it could save a recovery key and none is saved.

The one exception is **approving another device**. When you press *Verify* on a
new device, your other devices get "New sign-in" as a floating card on
whatever page they're on, and compare the emojis there. That request can come
at any time, and the new device waits for it, so it can't wait until you open
the Account page.

**This device:**

| State | Shown |
|---|---|
| Verified | "This device is verified…" |
| Not verified, another device and a recovery key | *Verify* and *Use recovery key* |
| Not verified, only another device | *Verify* |
| Not verified, only a recovery key | *Use recovery key* |
| Not verified, neither | A line saying there's nothing to verify it with |

*Verify* runs the emoji verification right there: waiting, the emojis, *They
match*, "Device verified". *Use recovery key* opens a field. A typo gives
"That isn't a recovery key", a valid key that doesn't fit the account gives
"That recovery key isn't right", and the right key ends in "Device verified".

**Recovery key:**

| State | Shown |
|---|---|
| Saved, this device has the secrets | "A recovery key is saved…" with *Make a new recovery key* |
| Saved, this device doesn't have them | "A recovery key is saved…" |
| Not saved, this device has the secrets | **Save a recovery key** with *Create recovery key* |
| Not saved, this device doesn't have them | Nothing (verify this device first) |

"Has the secrets" (`recovery.canCreate`) means `isCrossSigningReady()`, and
the backup key too when the account has a key backup. Without the backup key
the SDK silently leaves it out of Secret Storage, and the new recovery key
couldn't decrypt earlier messages.

*Create recovery key* and *Make a new recovery key* show the key with a *Copy
recovery key* link, *I've saved it* and *Cancel*. Nothing is uploaded until
*I've saved it*, so a key nobody wrote down is never put to use, and on
*Cancel* the old key keeps working.

Guests don't get the Encryption section at all. They aren't in encrypted
events (`session.matrix.hasPassword` is checked).

## What was changed

| File | Change |
|---|---|
| `web/src/lib/recovery.svelte.ts` | **New.** The logic: the callbacks, the status (`checkRecovery` sets `recovery.saved` and `recovery.canCreate`), creating and saving (`createRecoveryKey`, `saveRecoveryKey`), and restoring (`restoreWithRecoveryKey`). |
| `web/src/components/recoveryKey.svelte` | **New.** The card for every step. It only shows things and calls the functions it's given, like `verifyDevice.svelte`. |
| `web/src/pages/Account.svelte` | **New "Encryption" section**: this device's state and the recovery key, using the two cards. |
| `web/src/components/header.svelte` | The dot on the account button. |
| `web/src/lib/matrix.svelte.ts` | `createClient` gets `cryptoCallbacks: secretStorageCallbacks`. The start-up chain ends with `checkRecovery(c)`. `stop()` calls `resetRecovery()`. `takeOverEncryptionKeys` unsets the old Secret Storage key first, then checks again. |
| `web/src/lib/verification.svelte.ts` | `checkThisDevice` sets `verified`, and whether the account has another device (`hasOtherDevice`) or a recovery key (`canRecover`). `initiatedByMe` tells the Account page's flow apart from the floating one. "Later" is gone. |
| `web/src/components/verifyDevice.svelte` | "needed" gets `onRecover`. *Verify* and *Use recovery key* only show when their handler is passed, and the text fits which ones there are. No more *Later*. |
| `web/src/App.svelte` | The floating card only shows when another device asks to be approved (`!verification.initiatedByMe`). |
| `web/src/design/Board.svelte` | Samples of `recoveryKey` (every step, with and without an error), and of "needed" with each combination of buttons. |

## Things to know

- **Creating a key always makes a new one** (`setupNewSecretStorage: true`).
  The old recovery key stops working once the new one is saved. A device that
  has the secrets can do this at any time, e.g. when the old key is lost or
  someone else might have it.
- **Account data arrives late.** After a reload, the account data that says a
  recovery key exists often comes a few syncs after the first one. Checked too
  early, `isSecretStorageReady()` is false, and we'd offer a new key that would
  replace the saved one. So `checkRecovery` checks again when that account data
  arrives, and `listenForVerification` checks the device again when
  `m.cross_signing.master` arrives (otherwise a new device with only a recovery
  key wouldn't be offered *Use recovery key*).
- **The status is checked again by itself**: on that account data, when the
  account's keys change (`CryptoEvent.KeysChanged`), when the backup key arrives
  (`KeyBackupDecryptionKeyCached`), and when our own device list is fetched
  again (`DevicesUpdated`). That's how a device that was just verified also
  shows *Create recovery key* once the keys reach it. A check that finishes
  after a newer one, or after the verification ended, is ignored (`checkCount`,
  `markVerified`). Otherwise a check started just before "Device verified"
  would put "Verify this device" back.
- **Restoring never makes new cross-signing keys.** If `bootstrapCrossSigning`
  finds no keys locally or in Secret Storage, it **creates new ones**, which
  would replace the account's identity and untrust every device. So
  `restoreWithRecoveryKey` first checks that `m.cross_signing.master` is stored,
  and passes an `authUploadDeviceSigningKeys` that refuses any upload.
- **Taking over after a guest upgrade** (`takeOverEncryptionKeys`) makes new
  cross-signing keys and a new backup. With Secret Storage set up, the SDK
  would try to write them into it, which needs the old recovery key. So the old
  key is unset first (`secretStorage.setDefaultKeyId(null)`) and a new one is
  offered afterwards. In practice guests never have one, so this is a safety
  net.
- **A lost recovery key** can't be recovered. With a verified device left,
  *Make a new recovery key* replaces it. With none, there's no way back yet.

## Testing it

Tested in several browser sessions against the local Synapse (`mise run dev`),
at phone width:

1. **Browser A**: sign in with a password account. No pop-up, but a dot on the
   account button. Account → Encryption: "This device is verified" and *Create
   recovery key*. *Create*, *Copy* (the clipboard holds the same key), *I've
   saved it*, *Close*: "A recovery key is saved", and the dot is gone.
2. **Browser B**, same account: a dot. Account → Encryption shows *Verify* and
   *Use recovery key*. *Verify*: A, on its home page, gets the floating "New
   sign-in". *Approve*, the same emojis on A (floating) and B (Account page),
   *They match* on both, "Device verified". B then shows "This device is
   verified", and its dot is gone, also after a reload.
3. **Browser D**: *Use recovery key*. `not a key` → "That isn't a recovery
   key", a random valid key → "That recovery key isn't right", the real key →
   "Device verified". A shows nothing meanwhile. D is then cross-signing
   verified, has the backup key, and decrypts an earlier message from A.

In devtools → Network, saving shows `PUT …/account_data/m.secret_storage.*` and
`m.cross_signing.*`/`m.megolm_backup.v1`. Restoring only reads them.

Not tested by hand: "only a recovery key" in the real app (every test account
had other devices; the design board shows it), and `takeOverEncryptionKeys`
with Secret Storage set up. One emoji verification in the testing ended in
"Verification stopped" on both devices right after *Approve*; it didn't happen
again in the next runs, and the cause is unknown.
