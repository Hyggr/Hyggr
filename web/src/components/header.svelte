<script lang="ts">
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
	import Button from './button.svelte';
</script>

<div class="flex flex-row justify-between p-7">
	<h1 class="font-serif text-5xl font-bold">Hyggr</h1>

	<!-- TODO: make symbol instead of text -->
	<Button
		name={theme.current}
		onClick={toggleTheme}
		ariaLabel={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
	/>
</div>
