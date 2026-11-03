<script lang="ts">
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
</script>

<div class="p-7 flex flex-row justify-between">
	<h1 class="font-serif text-5xl font-bold">Hyggr</h1>

	<!-- TODO: make symbol instead of text -->
	<button
        class="border rounded-xl p-3 bg-subtle"
		onclick={toggleTheme}
		aria-label={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
	>
		{theme.current}
	</button>
</div>
