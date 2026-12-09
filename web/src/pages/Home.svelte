<script lang="ts">
	import { navigate } from '../lib/router.svelte.ts';
	import Button from '../components/button.svelte';
	import EventList from '../components/eventList.svelte';
	import SearchField from '../components/searchField.svelte';
	import Title from '../components/title.svelte';
	import { matrix, type EventSummary } from '../lib/matrix.svelte.ts';
	import { eventPath } from '../lib/format.ts';
	import { session } from '../lib/session.svelte.ts';
	import CirclePlus from '@iconify-svelte/akar-icons/circle-plus';

	let search = $state('');
	const query = $derived(search.trim().toLowerCase());
	// Events whose title or place has the search in it.
	const matching = (events: EventSummary[]) =>
		query
			? events.filter((e) => `${e.title} ${e.location ?? ''}`.toLowerCase().includes(query))
			: events;

	// An event is past once its date has gone by. Without a date it's upcoming.
	const isPast = (date: string | null) => !!date && new Date(date).getTime() < Date.now();
	let events = $derived(matching(matrix.events));
	let invites = $derived(matching(matrix.invites));
	let upcoming = $derived(events.filter((e) => !isPast(e.date)));
	let past = $derived(events.filter((e) => isPast(e.date)));

	// A guest is on one event's participant list, so their home is that event.
	const guestRoomId = $derived(
		session.matrix?.hasPassword === false
			? (matrix.events[0] ?? matrix.invites[0])?.roomId
			: undefined
	);
	$effect(() => {
		if (guestRoomId) navigate(eventPath(guestRoomId), { replace: true });
	});
</script>

<div class="mx-auto flex h-full max-w-md flex-row gap-4 px-3 pb-3">
	<!-- main content -->
	<div class="flex w-160 flex-col items-center gap-4 pb-100">
		<Title title="Plan Your Events" size="Large" />
		{#if session.matrix?.hasPassword}
			<Button
				name="Create event"
				icon={CirclePlus}
				ariaLabel="Create event"
				onClick={() => navigate('/create-event')}
				size="large"
				class="w-full"
			/>
		{:else}
			<div class="flex w-full flex-col items-center gap-2 rounded-md bg-surface p-4 text-center">
				<p class="text-body text-secondary">
					You joined as a guest, so you can't create events. Sign up to organise your own.
				</p>
				<Button name="Sign up" onClick={() => navigate('/create-account')} class="w-full" />
			</div>
		{/if}
		<SearchField
			showSearchIcon={true}
			label="Search events"
			placeholder="Search events"
			bind:value={search}
		/>
		{#if matrix.status === 'starting'}
			<p>Loading your events…</p>
		{:else if matrix.status === 'offline'}
			<p>Can't reach the homeserver. Trying again…</p>
		{/if}
		{#if query && !events.length && !invites.length}
			<p class="text-secondary">No events match "{search.trim()}".</p>
		{/if}
		<EventList title="Your events" events={upcoming} />
		<EventList title="Invited to events" events={invites} />
		<EventList title="Past events" events={past} />
	</div>
</div>
