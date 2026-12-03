<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import Button from '../components/button.svelte';
	import SearchField from '../components/searchField.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import { checkPassword, MAX_NAME_LENGTH, MAX_USERNAME_LENGTH } from '../lib/account.ts';
	import { register as matrixRegister } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte';

	let username = $state('');
	let displayname = $state('');
	let password = $state('');
	let error = $state('');
	let registering = $state(false);

	// Creates a Matrix account (through our server) and signs in to it.
	async function register() {
		const name = username.trim();
		if (!name || !password) {
			error = 'Enter a username and password.';
			return;
		}
		try {
			checkPassword(password);
		} catch (e) {
			error = errorMessage(e);
			return;
		}
		error = '';
		registering = true;
		try {
			await matrixRegister(name, password, displayname.trim());
			navigate('/home');
		} catch (e) {
			error = errorMessage(e);
		} finally {
			registering = false;
		}
	}
</script>

<div class="flex flex-col items-center">
	<div class="flex w-full max-w-100 flex-col gap-5 px-1.25">
		<div class="flex flex-col items-center">
			<Title title="Register account Screen" size="Large" />
		</div>

		<TextField text="Username: " />
		<SearchField label="Username" bind:value={username} maxlength={MAX_USERNAME_LENGTH} />

		<TextField text="Display name: " />
		<SearchField label="Display name" bind:value={displayname} maxlength={MAX_NAME_LENGTH} />

		<TextField text="Password: " />
		<SearchField type="password" label="Password" bind:value={password} />

		{#if error}
			<p class="text-cant-go">{error}</p>
		{/if}

		<div class="flex flex-col items-center">
			<Button name="Register" onClick={register} disabled={registering} />
			<Button variant="link" name="Have an account?" onClick={() => navigate('/')} class="mt-3" />
		</div>
	</div>
</div>
