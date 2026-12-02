<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import { upgradeGuest, username } from '../lib/account.ts';
	import { goBack } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	// Kept once the session is upgraded, for the "done" message.
	const name = username(session.matrix?.userId ?? '');
	const hadPassword = !!session.matrix?.hasPassword;

	let password = $state('');
	let repeated = $state('');
	let error = $state('');
	let busy = $state(false);
	let done = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (password !== repeated) {
			error = "The passwords don't match.";
			return;
		}
		error = '';
		busy = true;
		try {
			await upgradeGuest(password);
			done = true;
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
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

	{#if done}
		<p role="status" class="rounded-md bg-going/10 px-3 py-2 text-going">
			Your account is ready. Sign in with the username <strong>{name}</strong> and your password.
		</p>
		<Button name="Done" onClick={() => goBack('/home')} />
	{:else if hadPassword}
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
				label="Password"
				type="password"
				autocomplete="new-password"
				bind:value={password}
				hint="At least 8 characters."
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
