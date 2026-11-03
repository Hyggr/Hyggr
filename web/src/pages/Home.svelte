<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type InstanceConfig } from '../lib/api.ts';
	import { navigate } from '../lib/router.svelte.ts';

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
<h1 class="text-2xl font-bold font-serif">Plan Your Events</h1>

<!--add color to button-->
<button class="border rounded-xl p-1" onclick={() => navigate('/create-event')}>Create event</button>

<!-- Dev box for checking server -->
<div class="bg-gray-100">
	<h1>Server check</h1>
	{#if config}
		<p>Connected to the server for <strong>{config.serverName}</strong>.</p>
	{:else if error}
		<p class="error">Can't reach the server: {error}</p>
	{:else}
		<p>Connecting…</p>
	{/if}
	
	
	<style>
		.error {
			color: crimson;
		}
	</style>

</div>
