<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import Button from '../components/button.svelte';
	import SearchField from '../components/searchField.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import { login as matrixLogin } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte';

	let username = $state('');
	let password = $state('');
	let error = $state('');
	let loggingIn = $state(false);

	// Signs in to Synapse with the Matrix account's username (or email) and password.
	async function login() {
		const name = username.trim();
		if (!name || !password) {
			error = 'Enter your username or email, and your password.';
			return;
		}
		error = '';
		loggingIn = true;
		try {
			await matrixLogin(name, password);
			navigate('/home');
		} catch (e) {
			const code = (e as { errcode?: string }).errcode;
			if (code === 'M_FORBIDDEN') error = 'Wrong username, email or password.';
			else if (code === 'M_LIMIT_EXCEEDED') error = 'Too many tries. Wait a moment and try again.';
			else error = errorMessage(e);
		} finally {
			loggingIn = false;
		}
	}
</script>

<div class="flex flex-col items-center">
	<div class="flex w-full max-w-100 flex-col gap-5 px-1.25">
		<div class="flex flex-col items-center">
			<Title title="Login Screen" size="Large" />
		</div>
		<TextField text="Username or email: " />
		<SearchField label="Username or email" bind:value={username} />

		<TextField text="Password: " />
		<SearchField type="password" label="Password" bind:value={password} />

		{#if error}
			<p class="text-cant-go">{error}</p>
		{/if}

		<div class="flex flex-col items-center">
			<Button name="Login" onClick={login} disabled={loggingIn} />
			<Button
				variant="link"
				name="Forgot password?"
				onClick={() => navigate('/forgot-password')}
				class="mt-3"
			/>
			<Button
				variant="link"
				name="Don't have an account?"
				onClick={() => navigate('/register')}
				class="mt-3"
			/>
		</div>
	</div>
</div>
