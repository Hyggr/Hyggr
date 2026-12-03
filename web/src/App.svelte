<script lang="ts">
	import './app.css';
	import CreateEvent from './pages/CreateEvent.svelte';
	import { navigate, route } from './lib/router.svelte.ts';
	import { session } from './lib/session.svelte.ts';
	import { eventPath } from './lib/format.ts';
	import { matrix } from './lib/matrix.svelte.ts';
	import Header from './components/header.svelte';
	import Invitation from './pages/Invitation.svelte';
	import JoinEvent from './pages/JoinEvent.svelte';
	import ForgotPassword from './pages/ForgotPassword.svelte';
	import Login from './pages/Login.svelte';
	import Register from './pages/Register.svelte';
	import Home from './pages/Home.svelte';
	import EventPage from './pages/EventPage.svelte';
	import Account from './pages/Account.svelte';
	import CreateAccount from './pages/CreateAccount.svelte';
	import VerifyDevice from './components/verifyDevice.svelte';
	import {
		verification,
		requestVerification,
		acceptVerification,
		confirmEmoji,
		rejectEmoji,
		cancelVerification,
		later,
		close
	} from './lib/verification.svelte.ts';

	// "Verify this device" when nothing else is going on.
	const verifyStep = $derived(
		verification.step === 'idle' && verification.needed ? 'needed' : verification.step
	);
	// /home and /account are only for logged-in users: send everyone else to the
	// login page. Also runs when someone logs out while on one of them.
	const signedInOnly = ['/', '/account', '/create-event', '/create-account'];
	// Only accounts with a password may organise.
	const passwordOnly = ['/create-event'];
	$effect(() => {
		if (signedInOnly.includes(route.path) && !session.matrix) navigate('/login', { replace: true });
		else if (passwordOnly.includes(route.path) && !session.matrix?.hasPassword)
			navigate('/register', { replace: true });
	});

	// A guest is on one event's participant list, so their home is that event.
	const guest = $derived(!!session.matrix && !session.matrix.hasPassword);
	const onHome = $derived(route.path === '/' || route.path === '/home');
	const guestEvent = $derived(guest ? (matrix.events[0] ?? matrix.invites[0]) : undefined);
	$effect(() => {
		if (onHome && guestEvent) navigate(eventPath(guestEvent.roomId), { replace: true });
	});
</script>

<!-- The page fills the screen below the header, so the event page can fit its chat to it.
     Fixed to the window rather than 100dvh tall: in an installed app on Android, dvh
     can stay too tall after pull-to-refresh, making the whole page scroll.
     The page also draws behind the phone's bars (viewport-fit=cover in index.html), so
     they show the theme's canvas; the padding keeps the content clear of them. -->
<div
	class="fixed inset-0 flex flex-col pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]"
>
	<Header />
	<main class="min-h-0 w-full flex-1 overflow-y-auto bg-canvas">
		{#if verifyStep !== 'idle'}
			<!-- Floats over the bottom of the page instead of pushing it down. -->
			<div
				class="fixed inset-x-4 bottom-[max(1rem,env(safe-area-inset-bottom))] z-40 mx-auto max-w-md rounded-md shadow-lg"
			>
				<VerifyDevice
					step={verifyStep}
					emoji={verification.emoji}
					onStart={requestVerification}
					onAccept={acceptVerification}
					onConfirm={confirmEmoji}
					onReject={rejectEmoji}
					onCancel={cancelVerification}
					onLater={later}
					onClose={close}
				/>
			</div>
		{/if}
		{#if route.path === '/create-event'}
			<CreateEvent />
		{:else if route.path === '/invitation'}
			<!-- Invite links look like /invitation?token=…; the server turns the token into the event's room -->
			{@const token = new URLSearchParams(window.location.search).get('token') ?? ''}
			<Invitation {token} />
		{:else if route.path === '/join'}
			<!-- Picking who you are from the event's participant list, or adding your name: /join?token=… -->
			{@const token = new URLSearchParams(window.location.search).get('token') ?? ''}
			<JoinEvent {token} />
		{:else if route.path === '/register'}
			<Register />
		{:else if route.path === '/login'}
			<Login />
		{:else if route.path === '/forgot-password'}
			<ForgotPassword />
		{:else if route.path === '/account'}
			<Account />
		{:else if route.path === '/create-account'}
			<CreateAccount />
		{:else if route.path.startsWith('/event/')}
			{@const roomId = decodeURIComponent(route.path.slice('/event/'.length))}
			<!-- Keyed so opening another event starts from a fresh page -->
			{#key roomId}
				<EventPage {roomId} />
			{/key}
		{:else if guest && matrix.status === 'starting'}
			<p class="mx-auto max-w-md p-4 text-secondary">Loading your event…</p>
		{:else}
			<!-- Also for a guest whose event is gone. -->
			<Home />
		{/if}
	</main>
</div>
