<script lang="ts">
	import './app.css';
	import CreateEvent from './pages/CreateEvent.svelte';
	import { route } from './lib/router.svelte.ts';
	import Header from './components/header.svelte';
	import Invitation from './pages/Invitation.svelte';
	import Login from './pages/Login.svelte';
	import Register from './pages/Register.svelte';
	import Home from './pages/Home.svelte';
	import EventPage from './pages/EventPage.svelte';
</script>

<Header />
<main class="bg-canvas">
	{#if route.path === '/create-event'}
		<CreateEvent />
	{:else if route.path === '/invitation'}
		<Invitation />
	{:else if route.path === '/register'}
		<Register />
	{:else if route.path === '/home'}
		<Home />
	{:else if route.path.startsWith('/event/')}
		{@const roomId = decodeURIComponent(route.path.slice('/event/'.length))}
		<!-- Keyed so opening another event starts from a fresh page -->
		{#key roomId}
			<EventPage {roomId} />
		{/key}
	{:else}
		<Login />
	{/if}
</main>
