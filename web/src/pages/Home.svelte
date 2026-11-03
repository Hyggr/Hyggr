<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type InstanceConfig } from '../lib/api.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';
	// $state makes these reactive: the page updates when they change.
	let config = $state<InstanceConfig | null>(null);
	let error = $state('');

	onMount(async () => {
		try {
			config = await api.config();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	});
</script>

<!-- main content -->
<div class="flex flex-col items-center gap-2 pb-100">
	<h1 class="font-serif text-2xl font-bold">Plan Your Events</h1>
	<div class="flex w-full flex-row justify-between self-start">
		<h2 class="text-2xl font-bold">Your Events</h2>
		<button class="rounded-xl border border-default bg-surface p-1" aria-label="Show events">
			<ChevronDown class="h-5 w-5" />
		</button>
	</div>

	<!--add color to button-->
	<button
		class="rounded-xl border border-default bg-subtle p-1"
		onclick={() => navigate('/create-event')}>Create event</button
	>
</div>

<!-- Dev box for checking server -->
<div class="bg-subtle">
	<h2>Server check</h2>
	{#if config}
		<p>Connected to the server for <strong>{config.serverName}</strong>.</p>
	{:else if error}
		<p class="error">Can't reach the server: {error}</p>
	{:else}
		<p>Connecting…</p>
	{/if}
</div>

<style>
	.error {
		color: crimson;
	}
</style>
