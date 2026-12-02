<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import EventChat from '../components/eventChat.svelte';
	import EventSummary from '../components/eventSummary.svelte';
	import Tabs from '../components/tabs.svelte';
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
	// show in one place, under the switcher.
	let error = $state('');
	const reportErrors: ReportErrors = async (action) => {
		error = '';
		try {
			await action();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	};

	// The event and its chat sit side by side in a strip that snaps to one of
	// them: swipe it, or pick one with the switcher.
	type Page = 'event' | 'chat';
	let page = $state<Page>('event');
	let strip = $state<HTMLElement>();
	// Where a switcher tap is scrolling to, so the scroll on the way there
	// doesn't move the switcher back and forth.
	let scrollingTo: Page | null = null;

	// Opening another event starts on its summary.
	$effect(() => {
		void roomId;
		page = 'event';
		leftChatAt = Date.now();
		strip?.scrollTo({ left: 0 });
	});

	function show(next: string) {
		if ((next !== 'event' && next !== 'chat') || !strip) return;
		scrollingTo = next;
		select(next);
		strip.scrollTo({ left: next === 'chat' ? strip.clientWidth : 0, behavior: 'smooth' });
	}

	function onScroll() {
		if (!strip) return;
		const at: Page = strip.scrollLeft > strip.clientWidth / 2 ? 'chat' : 'event';
		if (scrollingTo) {
			if (at !== scrollingTo) return;
			scrollingTo = null;
		}
		select(at);
	}

	function select(next: Page) {
		if (next === page) return;
		if (page === 'chat') leftChatAt = Date.now();
		page = next;
	}

	// The Chat dot: messages from others that arrived while the summary was open.
	let leftChatAt = $state(Date.now());
	const unreadChat = $derived(
		page !== 'chat' && !!room?.messages.some((m) => !m.own && m.localTs > leftChatAt)
	);
</script>

<div class="mx-auto flex h-[calc(100dvh-5rem)] max-w-md flex-col gap-3 px-3">
	{#snippet back()}
		<Button variant="icon" onClick={() => navigate('/home')} ariaLabel="Back to home">
			<ChevronLeft class="h-4 w-4" />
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
	{:else if room.membership !== 'join'}
		<!-- No chat until you've joined: just the summary, with its Join button. -->
		{@render back()}
		<ErrorMessage message={error} />
		<div class="min-h-0 flex-1 overflow-y-auto pb-3">
			<EventSummary {roomId} {room} details={room.details} {reportErrors} />
		</div>
	{:else}
		<div class="flex items-center gap-2">
			{@render back()}
			<div class="flex-1">
				<Tabs
					id="event-page"
					label="Event page"
					bind:selected={() => page, show}
					tabs={[
						{ id: 'event', label: 'Event' },
						{ id: 'chat', label: 'Chat', dot: unreadChat ? 'new messages' : undefined }
					]}
				/>
			</div>
		</div>
		<ErrorMessage message={error} />
		<div
			bind:this={strip}
			onscroll={onScroll}
			class="scrollbar-none flex min-h-0 flex-1 snap-x snap-mandatory overflow-x-auto overscroll-x-contain"
		>
			<div
				id="event-page-panel-event"
				role="tabpanel"
				aria-labelledby="event-page-tab-event"
				class="w-full shrink-0 snap-start snap-always overflow-y-auto pb-3"
			>
				<EventSummary {roomId} {room} details={room.details} {reportErrors} />
			</div>
			<div
				id="event-page-panel-chat"
				role="tabpanel"
				aria-labelledby="event-page-tab-chat"
				class="flex w-full shrink-0 snap-start snap-always flex-col pb-3"
			>
				<EventChat {roomId} {room} {reportErrors} />
			</div>
		</div>
	{/if}
</div>
