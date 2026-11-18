<script lang="ts">
	import { matrix } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
	import Avatar from './avatar.svelte';
	import Button from './button.svelte';

	let name = $derived(matrix.displayName || session.matrix?.userId || '');
</script>

<div class="grid grid-cols-[1fr_auto_1fr] items-center px-7 pt-4 pb-2">
	<span aria-hidden="true"></span>
	<h1 class="text-center font-serif text-5xl font-bold">Hyggr</h1>

	<div class="flex flex-row items-center justify-end gap-2 sm:gap-4">
		{#if session.matrix}
			<!-- Opens your account settings -->
			<button
				onclick={() => navigate('/account')}
				aria-label="Account settings"
				class="flex max-w-48 items-center gap-2 rounded-full border border-default bg-surface p-1 font-bold hover:bg-subtle sm:pr-3"
			>
				<Avatar mxc={matrix.avatarUrl} {name} />
				<!-- Phones only have room for the avatar next to the title. -->
				<span class="hidden truncate text-sm sm:inline">{name}</span>
			</button>
		{/if}
		<Button
			name={theme.current}
			onClick={toggleTheme}
			ariaLabel={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
		/>
	</div>
</div>
