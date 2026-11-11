<script lang="ts">
	import { session } from '../lib/session.svelte.ts';
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
	import Button from './button.svelte';
	import TextField from './textField.svelte';
</script>

<div class="flex flex-row justify-between p-7">
	<h1 class="font-serif text-5xl font-bold">Hyggr</h1>

	<!-- TODO: make symbol instead of text -->
	<div class="flex flex-row items-center gap-4">
		{#if session.user}
			<TextField text={'Hello, ' + session.user.username} />
		{/if}
		<Button
			name={theme.current}
			onClick={toggleTheme}
			ariaLabel={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
		/>
	</div>
</div>
