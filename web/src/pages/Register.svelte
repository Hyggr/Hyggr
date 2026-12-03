<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import {
		checkEmail,
		checkPassword,
		confirmEmail,
		MAX_USERNAME_LENGTH,
		requestEmail,
		type PendingEmail
	} from '../lib/account.ts';
	import { register as matrixRegister } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte';

	let username = $state('');
	let email = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);
	// Set once the account exists and a link went to the email.
	let pending = $state<PendingEmail | null>(null);
	// Set once the account exists but the link couldn't be sent.
	let linkError = $state('');

	// Creates a Matrix account (through our server) and signs in to it. The
	// username is also the name shown to others, as typed (the username itself
	// is lowercased).
	async function register(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		const name = username.trim();
		if (!name || !password) {
			error = 'Enter a username and password.';
			return;
		}
		try {
			checkPassword(password);
			// Before the account exists, so a mistyped address isn't quietly dropped.
			if (email.trim()) checkEmail(email);
		} catch (e) {
			error = errorMessage(e);
			return;
		}
		error = '';
		busy = true;
		try {
			await matrixRegister(name, password, name);
		} catch (e) {
			error = errorMessage(e);
			busy = false;
			return;
		}
		if (email.trim()) {
			try {
				pending = await requestEmail(email);
			} catch (e) {
				linkError = errorMessage(e);
			}
		}
		busy = false;
		if (!pending && !linkError) navigate('/home');
	}

	async function finishEmail(e: SubmitEvent) {
		e.preventDefault();
		if (!pending || busy) return;
		busy = true;
		try {
			await confirmEmail(pending, password);
			navigate('/home');
		} catch (e) {
			error = errorMessage(e);
		} finally {
			busy = false;
		}
	}
</script>

<div class="flex flex-col items-center">
	{#if linkError}
		<div class="flex w-100 max-w-full flex-col gap-5 px-4 pb-10">
			<Title title="Your account is ready" size="ExtraLarge" />
			<p>We couldn't send the link to your email, so it isn't added yet.</p>
			<ErrorMessage message={linkError} />
			<p class="text-body-sm text-secondary">You can add it later on the Account page.</p>
			<div class="flex justify-center">
				<Button name="Continue" onClick={() => navigate('/home')} />
			</div>
		</div>
	{:else if pending}
		<form onsubmit={finishEmail} class="flex w-100 max-w-full flex-col gap-5 px-4 pb-10">
			<Title title="Check your email" size="ExtraLarge" />
			<p>
				Unless another account already has <strong>{pending.address}</strong>, we sent a link to it.
				Open it, then press Done.
			</p>
			<ErrorMessage message={error} />
			<div class="flex flex-col items-center gap-3">
				<Button type="submit" name="Done" disabled={busy} />
				<Button variant="mutedLink" name="Skip for now" onClick={() => navigate('/home')} />
			</div>
		</form>
	{:else}
		<form onsubmit={register} class="flex w-100 max-w-full flex-col gap-5 px-4 pb-10" novalidate>
			<Title title="Create an account" size="ExtraLarge" />
			<InputField
				label="Username"
				bind:value={username}
				oninput={() => (error = '')}
				maxlength={MAX_USERNAME_LENGTH}
				autocomplete="username"
				autocapitalize="none"
				hint="Shown to others, and what you sign in with. Letters, digits and . _ - only."
				bold
			/>
			<InputField
				label="Email (optional)"
				type="email"
				bind:value={email}
				autocomplete="email"
				placeholder="you@example.com"
				hint="Lets you reset your password if you forget it."
				bold
			/>
			<InputField
				label="Password"
				type="password"
				bind:value={password}
				oninput={() => (error = '')}
				autocomplete="new-password"
				bold
			/>
			<ErrorMessage message={error} />
			<div class="flex flex-col items-center gap-3">
				<Button type="submit" name="Register" disabled={busy} />
				<Button variant="link" name="Have an account?" onClick={() => navigate('/')} />
			</div>
		</form>
	{/if}
</div>
