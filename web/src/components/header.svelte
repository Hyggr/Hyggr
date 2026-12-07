<script lang="ts">
	import Moon from '@iconify-svelte/akar-icons/moon';
	import Sun from '@iconify-svelte/akar-icons/sun';
	import { matrix } from '../lib/matrix.svelte.ts';
	import { navigate, route } from '../lib/router.svelte.ts';
	import { recoveryNeeded } from '../lib/recovery.svelte.ts';
	import { session } from '../lib/session.svelte.ts';
	import { verification } from '../lib/verification.svelte.ts';
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
	import Avatar from './avatar.svelte';
	import Button from './button.svelte';

	let name = $derived(matrix.displayName || session.matrix?.userId || '');
	// Something to do under Encryption on the Account page: verify this device,
	// or save a recovery key.
	let attention = $derived(
		!!session.matrix?.hasPassword && (verification.needed || recoveryNeeded())
	);
</script>

<div class="grid grid-cols-[1fr_auto_1fr] items-center px-7 pt-4 pb-2">
	{#if session.matrix && !session.matrix.hasPassword && route.path !== '/create-account'}
		<!-- A guest can keep their account by choosing a password. -->
		<Button
			onClick={() => navigate('/create-account')}
			ariaLabel="Create account"
			size="small"
			class="justify-self-start"
		>
			<!-- Phones only have room for a short label next to the title. -->
			<span class="sm:hidden">Sign up</span>
			<span class="hidden sm:inline">Create account</span>
		</Button>
	{:else}
		<span aria-hidden="true"></span>
	{/if}
	<h1 class="text-center text-h1">
		{#if session.matrix}
			<a
				href="/home"
				onclick={(e) => {
					e.preventDefault();
					navigate('/home');
				}}
				class="rounded-md hover:opacity-80 focus-visible:outline-2 focus-visible:outline-accent-primary"
				>Hyggr</a
			>
		{:else}
			Hyggr
		{/if}
	</h1>

	<div class="flex flex-row items-center justify-end gap-2 sm:gap-4">
		{#if session.matrix}
			<!-- Opens your account settings -->
			<Button
				variant="pill"
				onClick={() => navigate('/account')}
				ariaLabel={attention ? 'Account settings: something to do' : 'Account settings'}
				class="relative max-w-48 sm:pr-3"
			>
				<Avatar mxc={matrix.avatarUrl} {name} />
				{#if attention}
					<!-- A dot on the avatar's corner. The border keeps it apart from the avatar. -->
					<span
						aria-hidden="true"
						class="absolute -top-0.5 -right-0.5 h-3 w-3 rounded-full border-2 border-surface bg-accent-glow"
					></span>
				{/if}
				<!-- Phones only have room for the avatar next to the title. -->
				<span class="hidden truncate text-body-sm sm:inline">{name}</span>
			</Button>
		{/if}
		<!-- Shows the theme you'd switch to: a sun in dark mode, a moon in light mode. -->
		<Button
			variant="icon"
			onClick={toggleTheme}
			ariaLabel={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
		>
			{#if theme.current === 'dark'}
				<Sun class="h-6 w-6" />
			{:else}
				<Moon class="h-6 w-6" />
			{/if}
		</Button>
	</div>
</div>
