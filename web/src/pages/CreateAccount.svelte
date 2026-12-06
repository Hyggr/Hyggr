<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import {
		checkEmail,
		checkPassword,
		confirmEmail,
		MIN_PASSWORD_LENGTH,
		requestEmail,
		upgradeGuest,
		username,
		type PendingEmail
	} from '../lib/account.ts';
	import { goBack } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	const name = $derived(username(session.matrix?.userId ?? ''));

	let email = $state('');
	let password = $state('');
	let repeated = $state('');
	let error = $state('');
	let busy = $state(false);
	let done = $state(false);
	// Set once the account has its password and a link went to the email.
	let pending = $state<PendingEmail | null>(null);
	// Set once the account has its password but the link couldn't be sent.
	let linkError = $state('');

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		if (password !== repeated) {
			error = "The passwords don't match.";
			return;
		}
		let address = '';
		try {
			checkPassword(password);
			// Before the upgrade, so a mistyped address isn't quietly dropped.
			if (email.trim()) address = checkEmail(email);
		} catch (err) {
			error = errorMessage(err);
			return;
		}
		error = '';
		busy = true;
		try {
			await upgradeGuest(password);
		} catch (err) {
			error = errorMessage(err);
			busy = false;
			return;
		}
		if (address) {
			try {
				pending = await requestEmail(address);
			} catch (err) {
				linkError = errorMessage(err);
			}
		}
		busy = false;
		if (!pending) done = true;
	}

	async function finishEmail(e: SubmitEvent) {
		e.preventDefault();
		if (!pending || busy) return;
		busy = true;
		try {
			await confirmEmail(pending, password);
			pending = null;
			done = true;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}

	function skipEmail() {
		pending = null;
		error = '';
		done = true;
	}
</script>

<div class="mx-auto flex max-w-md flex-col gap-7 px-6 pt-4 pb-10">
	<!-- The title is centred; the back button sits on the left without pushing it. -->
	<div class="relative flex items-center justify-center">
		<Button variant="icon" onClick={() => goBack('/home')} ariaLabel="Back" class="absolute left-0">
			<ChevronLeft class="h-6 w-6" />
		</Button>
		<Title title="Create account" size="ExtraLarge" />
	</div>

	{#if pending}
		<form onsubmit={finishEmail} class="flex flex-col gap-5">
			<p role="status" class="rounded-md bg-going/10 px-3 py-2 text-going">
				Your account is ready. Sign in with the username <strong>{name}</strong> and your password.
			</p>
			<p>
				Unless another account already has <strong>{pending.address}</strong>, we sent a link to it.
				Open it, then press Done.
			</p>
			<ErrorMessage message={error} />
			<div class="flex flex-col items-center gap-3">
				<Button type="submit" name="Done" disabled={busy} />
				<Button variant="mutedLink" name="Skip for now" onClick={skipEmail} />
			</div>
		</form>
	{:else if done}
		<p role="status" class="rounded-md bg-going/10 px-3 py-2 text-going">
			Your account is ready. Sign in with the username <strong>{name}</strong> and your password.
		</p>
		{#if linkError}
			<p>We couldn't send the link to your email, so it isn't added yet.</p>
			<ErrorMessage message={linkError} />
			<p class="text-body-sm text-secondary">You can add it later on the Account page.</p>
		{/if}
		<Button name="Done" onClick={() => goBack('/home')} />
	{:else if session.matrix?.hasPassword && !busy}
		<!-- Not while busy: the upgrade sets it before the email link is sent. -->
		<p class="text-secondary">Your account has a password already.</p>
	{:else}
		<p class="text-secondary">
			You joined as a guest. Choose a password to keep your account: you can then sign in on any
			device, create your own events and join others.
		</p>
		<form onsubmit={submit} class="flex flex-col gap-5">
			<div class="flex flex-col gap-1">
				<span class="text-body-sm text-secondary">Your username</span>
				<span class="text-label break-all">{name}</span>
			</div>
			<!-- Lets password managers save the username with the password. -->
			<input type="text" autocomplete="username" value={name} readonly hidden />
			<InputField
				label="Email (optional)"
				type="email"
				autocomplete="email"
				bind:value={email}
				oninput={() => (error = '')}
				placeholder="you@example.com"
				hint="Lets you reset your password if you forget it."
			/>
			<InputField
				label="Password"
				type="password"
				autocomplete="new-password"
				bind:value={password}
				hint={`At least ${MIN_PASSWORD_LENGTH} characters.`}
			/>
			<InputField
				label="Repeat password"
				type="password"
				autocomplete="new-password"
				bind:value={repeated}
			/>
			<ErrorMessage message={error} />
			<p class="text-body-sm text-secondary">
				Other devices signed in as you through the invite link will be signed out.
			</p>
			<Button type="submit" name="Create account" disabled={busy || !password || !repeated} />
		</form>
	{/if}
</div>
