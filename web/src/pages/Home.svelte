<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type InstanceConfig } from '../lib/api.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';
	import Button from '../components/button.svelte';
	import EventList from '../components/eventList.svelte';
	import TextField from '../components/textField.svelte';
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
<div class="flex flex-col items-center gap-4 pb-100">
	<h1 class="font-serif text-3xl font-bold">Plan Your Events</h1>
	<TextField searchIcon={true} />
	<EventList title="Your events" />
	<EventList title="Invited to events" />

	<!--add color to button-->
	<Button name="Create event" ariaLabel="Create event" onClick={() => navigate('/create-event')} />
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
