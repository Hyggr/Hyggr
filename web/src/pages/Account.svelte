<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Pencil from '@iconify-svelte/akar-icons/pencil';
	import Avatar from '../components/avatar.svelte';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import {
		confirmEmail,
		listEmails,
		removeAvatar,
		removeEmail,
		requestEmail,
		setAvatar,
		type PendingEmail
	} from '../lib/account.ts';
	import { setMyName } from '../lib/eventRoom.svelte.ts';
	import { matrix, signOut } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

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
			error = e instanceof Error ? e.message : String(e);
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

	// --- Sign out ---
	async function signOutAndLeave() {
		// A name-only account has no password, so signing out loses it for good.
		if (
			!session.matrix?.hasPassword &&
			!window.confirm(
				"Your account has no password, so you can't sign in to it again. Sign out anyway?"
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
		<button
			onclick={() => navigate('/home')}
			aria-label="Back to home"
			class="absolute left-0 rounded-lg p-1 text-primary hover:bg-subtle"
		>
			<ChevronLeft class="h-6 w-6" />
		</button>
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
		<div class="flex gap-4 text-sm font-bold">
			<button onclick={() => pictureInput?.click()} disabled={busy} class="text-accent-primary">
				{matrix.avatarUrl ? 'Change photo' : 'Add photo'}
			</button>
			{#if matrix.avatarUrl}
				<button
					onclick={() => run(removeAvatar, 'Picture removed.')}
					disabled={busy}
					class="text-secondary"
				>
					Remove
				</button>
			{/if}
		</div>
	</section>

	<ErrorMessage message={error} />
	{#if notice}
		<p role="status" class="rounded-lg bg-going/10 px-3 py-2 text-sm text-going">{notice}</p>
	{/if}

	<!-- Name -->
	<form onsubmit={saveName} class="flex flex-col gap-3">
		<InputField
			label="Display name"
			bind:value={name}
			oninput={() => (nameTouched = true)}
			maxlength={80}
			hint="Shown to friends in your events."
			bold
		/>
		<div class="flex flex-col gap-1">
			<span class="text-sm text-secondary">Matrix ID</span>
			<span class="break-all">{session.matrix?.userId}</span>
		</div>
		<Button type="submit" name="Save name" disabled={busy || !nameChanged} />
	</form>

	<!-- Email -->
	<section class="flex flex-col gap-3">
		<Title title="Email" />
		<p class="text-sm text-secondary">Used to recover your account if you forget your password.</p>

		{#if emails === null}
			<p class="text-secondary">Loading…</p>
		{:else}
			{#each emails as address (address)}
				<div
					class="flex items-center justify-between gap-2 rounded-xl border border-default bg-surface px-3 py-2"
				>
					<span class="truncate">{address}</span>
					<button
						onclick={() => remove(address)}
						disabled={busy}
						class="text-sm font-bold text-secondary"
					>
						Remove
					</button>
				</div>
			{/each}
		{/if}

		{#if !session.matrix?.hasPassword}
			<p class="text-sm text-secondary">
				Your account has no password, so an email can't be added to it yet.
			</p>
		{:else if pending}
			<form onsubmit={confirm} class="flex flex-col gap-3 rounded-xl bg-surface p-3">
				<p>
					We sent a link to <strong>{pending.address}</strong>. Open it, then enter your password to
					finish.
				</p>
				<InputField
					label="Password"
					type="password"
					autocomplete="current-password"
					bind:value={password}
				/>
				<div class="flex gap-3">
					<Button type="submit" name="Confirm email" disabled={busy} />
					<button
						type="button"
						onclick={() => {
							pending = null;
							password = '';
						}}
						class="text-sm font-bold text-secondary"
					>
						Cancel
					</button>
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

	<Button name="Sign out" variant="danger" onClick={signOutAndLeave} />
</div>
