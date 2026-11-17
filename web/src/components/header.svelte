<script lang="ts">
	import { matrix, signOut } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
	import Button from './button.svelte';
	import TextField from './textField.svelte';

	async function signOutAndLeave() {
		// A name-only account has no password, so signing out loses it for good.
		if (
			!session.matrix?.hasPassword &&
			!confirm("Your account has no password, so you can't sign in to it again. Sign out anyway?")
		)
			return;
		await signOut();
		navigate('/');
	}
</script>

<div class="grid grid-cols-[1fr_auto_1fr] items-center px-7 pt-4 pb-2">
	<span aria-hidden="true"></span>
	<h1 class="text-center font-serif text-5xl font-bold">Hyggr</h1>

	<!-- TODO: make symbol instead of text -->
	<div class="flex flex-row items-center justify-end gap-4">
		{#if session.user}
			<TextField text={'Hello, ' + session.user.username} />
	<div class="flex flex-row items-center gap-4">
		{#if session.matrix}
			<TextField text={'Hello, ' + (matrix.displayName || session.matrix.userId)} />
			<Button name="Sign out" onClick={signOutAndLeave} />
		{/if}
		<Button
			name={theme.current}
			onClick={toggleTheme}
			ariaLabel={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
		/>
	</div>
</div>
