<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import EventChat from '../components/eventChat.svelte';
	import EventSummary from '../components/eventSummary.svelte';
	import { openEventRoom, type EventRoom, type ReportErrors } from '../lib/eventRoom.svelte.ts';
	import { matrix } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { PLUGINS } from '../plugins/registry.ts';

	// Plugins whose messages get follow-ups, e.g. claims on a bring-list.
	const followUpMsgtypes = PLUGINS.filter((p) => p.followUps).map((p) => p.msgtype);

	let { roomId }: { roomId: string } = $props();

	let room = $state<EventRoom | null>(null);
	let signedIn = $derived(matrix.status !== 'signedOut');

	// Follow the room while signed in. The client starts after the page mounts on
	// a reload, so this reopens once it's there.
	$effect(() => {
		if (!signedIn) {
			room = null;
			return;
		}
		const opened = openEventRoom(roomId, followUpMsgtypes);
		room = opened.room;
		return opened.close;
	});

	// Every part of the page runs its actions through this, so their errors all
	// show in one place, below the summary.
	let error = $state('');
	const reportErrors: ReportErrors = async (action) => {
		error = '';
		try {
			await action();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	};
</script>

<div class="mx-auto flex h-[calc(100dvh-6rem)] max-w-md flex-col gap-4 px-3 pb-3">
	{#snippet back()}
		<Button variant="icon" onClick={() => navigate('/home')} ariaLabel="Back to home">
			<ChevronLeft class="h-6 w-6" />
		</Button>
	{/snippet}

	{#if !signedIn}
		{@render back()}
		<p class="rounded-md bg-surface p-4">
			<a href="/" class="font-bold text-accent-primary underline">Sign in</a> to see this event.
		</p>
	{:else if !room || room.status === 'loading'}
		{@render back()}
		<p class="rounded-md bg-surface p-4 text-secondary">Loading the event…</p>
	{:else if room.status === 'missing' || !room.details}
		{@render back()}
		<p class="rounded-md bg-surface p-4">
			This event doesn't exist, or you haven't been invited to it.
		</p>
	{:else}
		<EventSummary {roomId} {room} details={room.details} {reportErrors} {back} />
		<ErrorMessage message={error} />
		{#if room.membership === 'join'}
			<EventChat {roomId} {room} {reportErrors} />
		{/if}
	{/if}
</div>
