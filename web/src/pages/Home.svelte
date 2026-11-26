<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type InstanceConfig } from '../lib/api.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import Button from '../components/button.svelte';
	import EventList from '../components/eventList.svelte';
	import SearchField from '../components/searchField.svelte';
	import Title from '../components/title.svelte';
	import SpinWheel from '../components/spinWheel.svelte';
	import Poll from '../components/poll.svelte';
	import { matrix } from '../lib/matrix.svelte.ts';
	import { session } from '../lib/session.svelte.ts';
	// $state makes these reactive: the page updates when they change.
	let config = $state<InstanceConfig | null>(null);
	let error = $state('');

	// An event is past once its date has gone by. Without a date it's upcoming.
	const isPast = (date: string | null) => !!date && new Date(date).getTime() < Date.now();
	let upcoming = $derived(matrix.events.filter((e) => !isPast(e.date)));
	let past = $derived(matrix.events.filter((e) => isPast(e.date)));

	onMount(async () => {
		try {
			config = await api.config();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	});
</script>

<div class="flex w-full flex-col items-center">
	<!-- main content -->
	<div class="flex w-160 flex-col items-center gap-4 pb-100">
		<Title title="Plan Your Events" size="ExtraLarge" />
		<SearchField showSearchIcon={true} />
		{#if matrix.status === 'starting'}
			<p>Loading your events…</p>
		{:else if matrix.status === 'offline'}
			<p>Can't reach the homeserver. Trying again…</p>
		{/if}
		<EventList title="Your events" events={upcoming} />
		<EventList title="Invited to events" events={matrix.invites} />
		<EventList title="Past events" events={past} />

		{#if session.matrix?.hasPassword}
			<!--add color to button-->
			<Button
				name="Create event"
				symbol="../static/Vector.svg"
				ariaLabel="Create event"
				onClick={() => navigate('/create-event')}
			/>
		{:else}
			<p class="text-center text-body-sm text-secondary">
				You joined as a guest, so you can't create events. Sign up to organise your own.
			</p>
		{/if}
	</div>

	<!-- Dev box for checking server -->
	<div class="flex w-100 flex-col gap-5 bg-subtle p-5">
		<Title title="Server check" />
		{#if config}
			<p>Connected to the server for <strong>{config.serverName}</strong>.</p>
		{:else if error}
			<p class="text-cant-go">Can't reach the server: {error}</p>
		{:else}
			<p>Connecting…</p>
		{/if}
		<Title title="Create Event" />
		<Button
			name="Create event"
			symbol="../static/Vector.svg"
			ariaLabel="Create event"
			onClick={() => navigate('/create-event')}
		/>
		<Title title="Invite example" />
		<Button
			name="Invite example"
			ariaLabel="Invite example"
			onClick={() => navigate('/invitation')}
		/>
		<SpinWheel
			options={['Pizza', 'Sushi', 'Burgers', 'Picnic', 'Kebab']}
			title="Spin the wheel"
			subtitle="Can't decide? Let the wheel pick."
			onResult={(choice) => console.log('Wheel picked:', choice)}
		/>
		<Poll
			question="Which movie to watch?"
			options={['Rush hour', 'Rush hour 2', 'Rush hour 3']}
			votes={[0, 0, 0]}
			onVote={(index) => console.log('Poll vote:', index)}
		/>
	</div>
</div>
