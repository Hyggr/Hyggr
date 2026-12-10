<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Pencil from '@iconify-svelte/akar-icons/pencil';
	import Avatar from '../components/avatar.svelte';
	import Button from '../components/button.svelte';
	import Checkbox from '../components/checkbox.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import SelectField from '../components/selectField.svelte';
	import Title from '../components/title.svelte';
	import {
		confirmEmail,
		listEmails,
		MAX_NAME_LENGTH,
		removeAvatar,
		removeEmail,
		requestEmail,
		setAvatar,
		setEmailsOnEventChanges,
		watchEmailsOnEventChanges,
		type PendingEmail
	} from '../lib/account.ts';
	import { setMyName } from '../lib/eventRoom.svelte.ts';
	import { checkPush, disablePush, enablePush, push } from '../lib/push.svelte.ts';
	import {
		experiments,
		PALETTES,
		PINNED_LAYOUTS,
		setPalette,
		setPinnedLayout,
		type Palette
	} from '../lib/experiments.svelte.ts';
	import { matrix, signOut } from '../lib/matrix.svelte.ts';
	import { goBack, navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';
	import RecoveryKey from '../components/recoveryKey.svelte';
	import VerifyDevice from '../components/verifyDevice.svelte';
	import {
		closeRecovery,
		createRecoveryKey,
		enterRecoveryKey,
		recovery,
		restoreWithRecoveryKey,
		saveRecoveryKey
	} from '../lib/recovery.svelte.ts';
	import {
		cancelVerification,
		close as closeVerification,
		confirmEmoji,
		rejectEmoji,
		requestVerification,
		verification
	} from '../lib/verification.svelte.ts';

	// This device's own verification, started here with "Verify". (Approving
	// another device floats over every page instead, see App.svelte.)
	const verifying = $derived(verification.initiatedByMe && verification.step !== 'idle');
	// Entering the recovery key on a new device.
	const restoring = $derived(['enter', 'restoring', 'restored'].includes(recovery.step));
	// Making a recovery key.
	const creating = $derived(['show', 'saving', 'saved'].includes(recovery.step));

	let error = $state('');
	let busy = $state(false);
	/** A short "Saved" style note after something worked. */
	let notice = $state('');

	// Runs one change at a time and shows what went wrong, if anything.
	async function run(action: () => Promise<void>, done?: string) {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await action();
			if (done) notice = done;
		} catch (e) {
			error = errorMessage(e);
		} finally {
			busy = false;
		}
	}

	// --- Picture ---
	let pictureInput = $state<HTMLInputElement>();
	function changePicture() {
		const file = pictureInput?.files?.[0];
		if (!file) return;
		run(() => setAvatar(file), 'Picture updated.').then(() => {
			if (pictureInput) pictureInput.value = '';
		});
	}

	// --- Name ---
	// Starts from your current name once it has loaded, unless you've typed one.
	let name = $state('');
	let nameTouched = false;
	$effect(() => {
		if (!nameTouched) name = matrix.displayName;
	});
	let nameChanged = $derived(name.trim() !== '' && name.trim() !== matrix.displayName);

	function saveName(e: SubmitEvent) {
		e.preventDefault();
		run(() => setMyName(name), 'Name saved.');
	}

	// --- Email ---
	let emails = $state<string[] | null>(null);
	let newEmail = $state('');
	let pending = $state<PendingEmail | null>(null);
	let password = $state('');

	async function loadEmails() {
		try {
			emails = await listEmails();
		} catch {
			emails = [];
		}
	}
	// Once the client is running (also after a page reload).
	$effect(() => {
		if (matrix.status === 'ready' && emails === null) loadEmails();
	});

	function sendLink(e: SubmitEvent) {
		e.preventDefault();
		run(async () => {
			pending = await requestEmail(newEmail);
			newEmail = '';
		});
	}

	function confirm(e: SubmitEvent) {
		e.preventDefault();
		const p = pending;
		if (!p) return;
		if (!password) {
			error = 'Enter your password.';
			return;
		}
		run(async () => {
			await confirmEmail(p, password);
			pending = null;
			password = '';
			await loadEmails();
		}, 'Email added.');
	}

	function remove(address: string) {
		run(async () => {
			await removeEmail(address);
			await loadEmails();
		}, 'Email removed.');
	}

	// --- Notifications ---
	let eventChangeEmails = $state(true);
	$effect(() => {
		if (matrix.status === 'ready')
			return watchEmailsOnEventChanges((on) => (eventChangeEmails = on));
	});

	// Push notifications are per device, so this asks the browser and Synapse.
	let pushOn = $state(false);
	$effect(() => {
		if (matrix.status !== 'ready') return;
		checkPush()
			.then(() => (pushOn = push.on))
			.catch(() => {});
	});

	async function togglePush() {
		const on = pushOn;
		await run(
			() => (on ? enablePush() : disablePush()),
			on ? 'Push notifications turned on.' : 'Push notifications turned off.'
		);
		pushOn = push.on;
	}

	async function toggleEventChangeEmails() {
		const on = eventChangeEmails;
		await run(
			() => setEmailsOnEventChanges(on),
			on ? 'Emails about changes turned on.' : 'Emails about changes turned off.'
		);
		// Not saved: back to what it was.
		if (error) eventChangeEmails = !on;
	}

	// --- Sign out ---
	async function signOutAndLeave() {
		// A guest has no password: they come back through the event's invite link.
		if (
			!session.matrix?.hasPassword &&
			!window.confirm(
				"You joined as a guest. To sign in again, open the event's invite link and pick your name. Sign out?"
			)
		)
			return;
		await signOut();
		navigate('/');
	}
</script>

<div class="mx-auto flex max-w-md flex-col gap-7 px-6 pt-4 pb-10">
	<!-- The title is centred; the back button sits on the left without pushing it. -->
	<div class="relative flex items-center justify-center">
		<Button variant="icon" onClick={() => goBack('/home')} ariaLabel="Back" class="absolute left-0">
			<ChevronLeft class="h-6 w-6" />
		</Button>
		<Title title="Account" size="ExtraLarge" />
	</div>

	<!-- Picture -->
	<section class="flex flex-col items-center gap-3">
		<label
			class="relative cursor-pointer rounded-full focus-within:outline-2 focus-within:outline-accent-primary"
		>
			<Avatar
				mxc={matrix.avatarUrl}
				name={matrix.displayName || session.matrix?.userId || ''}
				size="large"
			/>
			<span
				class="absolute right-0 bottom-0 flex h-9 w-9 items-center justify-center rounded-full border border-default bg-surface"
			>
				<Pencil class="h-4 w-4" />
			</span>
			<input
				bind:this={pictureInput}
				type="file"
				accept="image/*"
				disabled={busy}
				onchange={changePicture}
				class="sr-only"
				aria-label="Change picture"
			/>
		</label>
		<div class="flex gap-4">
			<Button
				variant="link"
				name={matrix.avatarUrl ? 'Change photo' : 'Add photo'}
				onClick={() => pictureInput?.click()}
				disabled={busy}
			/>
			{#if matrix.avatarUrl}
				<Button
					variant="mutedLink"
					name="Remove"
					onClick={() => run(removeAvatar, 'Picture removed.')}
					disabled={busy}
				/>
			{/if}
		</div>
	</section>

	<ErrorMessage message={error} />
	{#if notice}
		<p role="status" class="rounded-md bg-going/10 px-3 py-2 text-body-sm text-going">{notice}</p>
	{/if}

	<!-- Name -->
	<form onsubmit={saveName} class="flex flex-col gap-3">
		<InputField
			label="Display name"
			bind:value={name}
			oninput={() => (nameTouched = true)}
			maxlength={MAX_NAME_LENGTH}
			hint="Shown to friends in your events."
			bold
		/>
		<div class="flex flex-col gap-1">
			<span class="text-body-sm text-secondary">Matrix ID</span>
			<span class="break-all">{session.matrix?.userId}</span>
		</div>
		<Button type="submit" name="Save name" disabled={busy || !nameChanged} />
	</form>

	<!-- Email -->
	<section class="flex flex-col gap-3">
		<Title title="Email" />
		<p class="text-body-sm text-secondary">
			Used to recover your account if you forget your password.
		</p>

		{#if emails === null}
			<p class="text-secondary">Loading…</p>
		{:else}
			{#each emails as address (address)}
				<div
					class="flex items-center justify-between gap-2 rounded-md border border-default bg-surface px-3 py-2"
				>
					<span class="truncate">{address}</span>
					<Button
						variant="mutedLink"
						name="Remove"
						ariaLabel={'Remove ' + address}
						onClick={() => remove(address)}
						disabled={busy}
					/>
				</div>
			{/each}
		{/if}

		{#if !session.matrix?.hasPassword}
			<p class="text-body-sm text-secondary">
				You joined as a guest, so an email can't be added to your account. Create an account to add
				one.
			</p>
			<Button
				name="Create account"
				onClick={() => navigate('/create-account')}
				class="self-start"
			/>
		{:else if pending}
			<form onsubmit={confirm} class="flex flex-col gap-3 rounded-md bg-surface p-3">
				<p>
					Unless another account already has <strong>{pending.address}</strong>, we sent a link to
					it. Open it, then enter your password to finish.
				</p>
				<InputField
					label="Password"
					type="password"
					autocomplete="current-password"
					bind:value={password}
				/>
				<div class="flex gap-3">
					<Button type="submit" name="Confirm email" disabled={busy} />
					<Button
						variant="mutedLink"
						name="Cancel"
						onClick={() => {
							pending = null;
							password = '';
						}}
					/>
				</div>
			</form>
		{:else}
			<form onsubmit={sendLink} class="flex flex-col gap-3">
				<InputField
					label={emails?.length ? 'Add another email' : 'Add an email'}
					type="email"
					autocomplete="email"
					placeholder="you@example.com"
					bind:value={newEmail}
				/>
				<Button type="submit" name="Send confirmation link" disabled={busy || !newEmail.trim()} />
			</form>
		{/if}
	</section>

	{#if push.supported || push.needsInstall || session.matrix?.hasPassword}
		<!-- Notifications -->
		<section class="flex flex-col gap-3">
			<Title title="Notifications" />
			{#if push.supported}
				<Checkbox
					label="Push notifications on this device"
					hint="New messages in your events, also when Hyggr is closed."
					bind:checked={pushOn}
					onchange={togglePush}
					disabled={busy}
				/>
			{:else if push.needsInstall}
				<p class="text-body-sm text-secondary">
					To get push notifications on an iPhone or iPad, add Hyggr to your Home Screen (Share, then
					"Add to Home Screen") and open it from there.
				</p>
			{/if}
			{#if session.matrix?.hasPassword}
				<Checkbox
					label="Email me when an event's date or place changes"
					hint={emails === null
						? undefined
						: emails.length
							? 'Sent to your email a few minutes after an organiser changes it.'
							: 'Add an email above to get these.'}
					bind:checked={eventChangeEmails}
					onchange={toggleEventChangeEmails}
					disabled={busy}
				/>
			{/if}
		</section>
	{/if}

	<!-- Encryption: verifying this device and the recovery key. Guests are never in encrypted events. -->
	{#if session.matrix?.hasPassword}
		<section class="flex flex-col gap-3">
			<Title title="Encryption" />

			<!-- This device -->
			{#if restoring}
				<RecoveryKey
					step={recovery.step as 'enter' | 'restoring' | 'restored'}
					error={recovery.error}
					onRestore={restoreWithRecoveryKey}
					onClose={closeRecovery}
				/>
			{:else if verifying}
				<VerifyDevice
					step={verification.step as 'waiting' | 'emoji' | 'done' | 'cancelled'}
					emoji={verification.emoji}
					onConfirm={confirmEmoji}
					onReject={rejectEmoji}
					onCancel={cancelVerification}
					onClose={closeVerification}
				/>
			{:else if verification.verified}
				<p class="text-body-sm text-secondary">
					This device is verified: it can read your encrypted messages, also earlier ones.
				</p>
			{:else if verification.hasOtherDevice || verification.canRecover}
				<VerifyDevice
					step="needed"
					onStart={verification.hasOtherDevice ? requestVerification : undefined}
					onRecover={verification.canRecover ? enterRecoveryKey : undefined}
				/>
			{:else}
				<p class="text-body-sm text-secondary">
					This device isn't verified, and there's no other device or recovery key to verify it with.
				</p>
			{/if}

			<!-- Recovery key -->
			{#if creating}
				<RecoveryKey
					step={recovery.step as 'show' | 'saving' | 'saved'}
					recoveryKey={recovery.key}
					error={recovery.error}
					onSaved={saveRecoveryKey}
					onClose={closeRecovery}
				/>
			{:else if recovery.saved && recovery.canCreate}
				<RecoveryKey step="replace" onCreate={createRecoveryKey} />
			{:else if recovery.saved}
				<p class="text-body-sm text-secondary">
					A recovery key is saved. On a new device without another one to approve it, choose "Use
					recovery key" here.
				</p>
			{:else if recovery.canCreate}
				<RecoveryKey step="offer" onCreate={createRecoveryKey} />
			{/if}
		</section>
	{/if}

	<section class="flex flex-col gap-3">
		<Title title="Preferences" />
		<p class="text-body-sm text-secondary">Only changed on this device.</p>
		<SelectField
			label="Pinned messages"
			options={Object.entries(PINNED_LAYOUTS).map(([value, label]) => ({ value, label }))}
			bind:value={() => experiments.pinnedLayout, setPinnedLayout}
		/>
		<div class="flex flex-col gap-2">
			<span class="text-body">Colors</span>
			<div class="flex gap-4">
				{#each Object.entries(PALETTES) as [value, label] (value)}
					{@const chosen = experiments.palette === value}
					<!-- Each swatch shows its own palette: the page color with the accent. -->
					<Button
						variant="pill"
						ariaLabel={label}
						pressed={chosen}
						onClick={() => setPalette(value as Palette)}
						class={chosen ? 'outline-2 outline-offset-2 outline-accent-primary' : ''}
					>
						<span data-palette={value} class="flex h-8 w-8 overflow-hidden rounded-full">
							<span class="flex-1 bg-canvas"></span>
							<span class="flex-1 bg-accent-primary"></span>
						</span>
					</Button>
				{/each}
			</div>
		</div>
	</section>

	<Button name="Sign out" variant="danger" onClick={signOutAndLeave} />
</div>
