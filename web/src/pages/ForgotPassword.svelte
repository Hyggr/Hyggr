<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import {
		MIN_PASSWORD_LENGTH,
		requestPasswordReset,
		resetPassword,
		type PendingEmail
	} from '../lib/account.ts';
	import { goBack, navigate } from '../lib/router.svelte.ts';

	// Kept for the tab, so the request survives a reload while you open the link,
	// e.g. a phone dropping the page when you switch to the mail app.
	const PENDING_KEY = 'hyggr:password-reset';

	function loadPending(): PendingEmail | null {
		try {
			const saved = sessionStorage.getItem(PENDING_KEY);
			return saved ? (JSON.parse(saved) as PendingEmail) : null;
		} catch {
			return null;
		}
	}

	function savePending(p: PendingEmail | null) {
		pending = p;
		try {
			if (p) sessionStorage.setItem(PENDING_KEY, JSON.stringify(p));
			else sessionStorage.removeItem(PENDING_KEY);
		} catch {
			// Without storage, it's only kept until the page reloads.
		}
	}

	let email = $state('');
	let password = $state('');
	let pending = $state<PendingEmail | null>(loadPending());
	let error = $state('');
	let busy = $state(false);

	async function run(action: () => Promise<void>) {
		if (busy) return;
		error = '';
		busy = true;
		try {
			await action();
		} catch (e) {
			error = errorMessage(e);
		} finally {
			busy = false;
		}
	}

	function sendLink(e: SubmitEvent) {
		e.preventDefault();
		run(async () => {
			savePending(await requestPasswordReset(email));
		});
	}

	function setPassword(e: SubmitEvent) {
		e.preventDefault();
		const p = pending;
		if (!p) return;
		run(async () => {
			await resetPassword(p, password);
			savePending(null);
			navigate('/home', { replace: true });
		});
	}
</script>

<div class="mx-auto flex max-w-md flex-col gap-7 px-6 pt-4 pb-10">
	<!-- The title is centred; the back button sits on the left without pushing it. -->
	<div class="relative flex items-center justify-center">
		<Button
			variant="icon"
			onClick={() => goBack('/login')}
			ariaLabel="Back"
			class="absolute left-0"
		>
			<ChevronLeft class="h-6 w-6" />
		</Button>
		<Title title="Forgot password" size="ExtraLarge" />
	</div>

	{#if !pending}
		<form onsubmit={sendLink} class="flex flex-col gap-5">
			<p class="text-secondary">
				Enter the email on your account, and we'll send you a link to choose a new password.
			</p>
			<InputField
				label="Email"
				type="email"
				autocomplete="email"
				placeholder="you@example.com"
				bind:value={email}
			/>
			<ErrorMessage message={error} />
			<Button type="submit" name="Send link" disabled={busy || !email.trim()} />
		</form>
	{:else}
		<form onsubmit={setPassword} class="flex flex-col gap-5">
			<p class="text-secondary">
				If an account has <strong>{pending.address}</strong>, we sent a link to it. Open the link,
				then choose your new password here.
			</p>
			<!-- Lets password managers save the new password for this account. -->
			<input type="text" autocomplete="username" value={pending.address} readonly hidden />
			<InputField
				label="New password"
				type="password"
				autocomplete="new-password"
				bind:value={password}
				hint={`At least ${MIN_PASSWORD_LENGTH} characters.`}
			/>
			<ErrorMessage message={error} />
			<p class="text-body-sm text-secondary">Your other devices stay signed in.</p>
			<Button type="submit" name="Set password" disabled={busy || !password} />
			<Button
				variant="link"
				name="Use another email"
				onClick={() => {
					savePending(null);
					password = '';
					error = '';
				}}
			/>
		</form>
	{/if}
</div>
