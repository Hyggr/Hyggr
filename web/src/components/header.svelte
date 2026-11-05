<script lang="ts">
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
</script>

<div class="flex flex-row justify-between p-7">
	<h1 class="font-serif text-5xl font-bold">Hyggr</h1>

	<!-- TODO: make symbol instead of text -->
	<button
		class="rounded-xl border-default bg-subtle p-3"
		onclick={toggleTheme}
		aria-label={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
	>
		{theme.current}
	</button>
</div>
