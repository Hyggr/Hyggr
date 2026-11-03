<script lang="ts">
	import './app.css';
	import Home from './pages/Home.svelte';
	import CreateEvent from './pages/CreateEvent.svelte';
	import { route } from './lib/router.svelte.ts';
	import Header from './components/header.svelte';
</script>

<Header />
<main class="bg-canvas">
	{#if route.path === '/create-event'}
		<CreateEvent />
	{:else}
		<Home />
	{/if}
</main>
