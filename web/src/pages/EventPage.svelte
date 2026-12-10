<script lang="ts">
	import { closeNotifications } from '../lib/push.svelte.ts';
	import { errorMessage } from '../lib/errors.ts';
	import ChatBubble from '@iconify-svelte/akar-icons/chat-bubble';
	import Pin from '@iconify-svelte/akar-icons/pin';
	import { tick } from 'svelte';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import EventChat from '../components/eventChat.svelte';
	import EventPinned from '../components/eventPinned.svelte';
	import EventSummary from '../components/eventSummary.svelte';
	import Sheet from '../components/sheet.svelte';
	import Tabs from '../components/tabs.svelte';
	import Title from '../components/title.svelte';
	import {
		markRead,
		openEventRoom,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { experiments, type PinnedLayout } from '../lib/experiments.svelte.ts';
	import { matrix } from '../lib/matrix.svelte.ts';
	import { SeenPins } from '../lib/seenPins.svelte.ts';
	import { PLUGINS } from '../plugins/registry.ts';

	// Plugins whose messages get follow-ups, e.g. claims on a bring-list.
	const followUpMsgtypes = PLUGINS.filter((p) => p.followUps).map((p) => p.msgtype);
	const notices = Object.assign({}, ...PLUGINS.map((p) => p.notices ?? {}));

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
		const opened = openEventRoom(roomId, followUpMsgtypes, notices);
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
			error = errorMessage(e);
		}
	};

	// The event and its chat (and the pinned messages, in that layout) sit side
	// by side in a strip that snaps to one of them: swipe it, or pick one with
	// the switcher.
	type Page = 'event' | 'chat' | 'pinned';
	// Each layout's pages, and the one the pinned messages are on (the popup
	// opens over the chat instead).
	const LAYOUTS: Record<PinnedLayout, { pages: Page[]; pinsPage: Page | null }> = {
		event: { pages: ['event', 'chat'], pinsPage: 'event' },
		popup: { pages: ['event', 'chat'], pinsPage: null },
		tab: { pages: ['event', 'chat', 'pinned'], pinsPage: 'pinned' }
	};
	const layout = $derived(experiments.pinnedLayout);
	const { pages, pinsPage } = $derived(LAYOUTS[layout]);
	let page = $state<Page>('event');
	let strip = $state<HTMLElement>();
	let chatPanel = $state<HTMLElement>();
	// Where a switcher tap is scrolling to, so the scroll on the way there
	// doesn't move the switcher back and forth.
	let scrollingTo: Page | null = null;

	// Opening another event starts on its summary.
	$effect(() => {
		void roomId;
		page = 'event';
		strip?.scrollTo({ left: 0 });
	});

	// Also when coming back to the page, for notifications shown while it was hidden.
	$effect(() => {
		const close = () => {
			if (document.visibilityState === 'visible') closeNotifications(roomId).catch(() => {});
		};
		close();
		document.addEventListener('visibilitychange', close);
		return () => document.removeEventListener('visibilitychange', close);
	});

	// What's in the chat while it's open has been read.
	$effect(() => {
		if (page !== 'chat' || !room?.messages.length || room.membership !== 'join') return;
		markRead(roomId).catch(() => {
			// Tried again with the next message.
		});
	});

	// Leaving the chat closes the on-screen keyboard: the message box would
	// otherwise keep the focus off screen.
	$effect(() => {
		if (page !== 'chat' && chatPanel?.contains(document.activeElement)) {
			(document.activeElement as HTMLElement).blur();
		}
	});

	function show(next: string) {
		const i = pages.indexOf(next as Page);
		if (i < 0 || !strip) return;
		scrollingTo = pages[i];
		page = pages[i];
		strip.scrollTo({ left: i * strip.clientWidth, behavior: 'smooth' });
	}

	function onScroll() {
		if (!strip) return;
		const at = pages[Math.round(strip.scrollLeft / strip.clientWidth)];
		if (!at) return;
		if (scrollingTo) {
			if (at !== scrollingTo) return;
			scrollingTo = null;
		}
		page = at;
	}

	// The Chat dot: messages from others you haven't read.
	const unreadChat = $derived(page !== 'chat' && !!room?.unread.count);

	const pinnedLabel = (r: EventRoom) =>
		r.pinned.length ? `Pinned (${r.pinned.length})` : 'Pinned';

	// Pins you haven't seen yet get a dot where the pinned messages are opened.
	const seen = $derived(new SeenPins(roomId));
	const newPins = $derived(!!room && seen.hasNew(room.pinned));
	const pinsDot = (where: Page) => (newPins && pinsPage === where ? 'new pins' : undefined);

	let chat = $state<EventChat>();
	let pinsSheet = $state<Sheet>();

	async function jumpToMessage(id: string) {
		pinsSheet?.close();
		show('chat');
		await tick();
		await chat?.jumpTo(id);
	}
</script>

<div class="mx-auto flex h-full max-w-md flex-col gap-3">
	{#if !signedIn}
		<p class="rounded-md bg-surface p-4">
			<a href="/" class="font-bold text-accent-primary underline">Sign in</a> to see this event.
		</p>
	{:else if !room || room.status === 'loading'}
		<p class="rounded-md bg-surface p-4 text-secondary">Loading the event…</p>
	{:else if room.status === 'missing' || !room.details}
		<p class="rounded-md bg-surface p-4">
			This event doesn't exist, or you haven't been invited to it.
		</p>
	{:else if room.membership !== 'join'}
		<!-- No chat until you've joined: just the summary, with its Join button. -->
		<ErrorMessage message={error} />
		<div class="min-h-0 flex-1 overflow-y-auto pb-3">
			<EventSummary {roomId} {room} details={room.details} {reportErrors} />
		</div>
	{:else}
		<Tabs
			id="event-page"
			label="Event page"
			look="dots"
			bind:selected={() => page, show}
			tabs={[
				{ id: 'event', label: 'Event', dot: pinsDot('event') },
				{ id: 'chat', label: 'Chat', dot: unreadChat ? 'new messages' : undefined },
				...(layout === 'tab' ? [{ id: 'pinned', label: 'Pinned', dot: pinsDot('pinned') }] : [])
			]}
		/>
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
				{#if room.unread.first}
					{@const first = room.unread.first}
					<Button variant="secondary" onClick={() => jumpToMessage(first)} class="mb-3 w-full">
						<ChatBubble class="h-5 w-5 text-accent-primary" aria-hidden="true" />
						{room.unread.count === 1 ? '1 unread message' : `${room.unread.count} unread messages`}
						<span class="text-accent-primary">Jump to them</span>
					</Button>
				{/if}
				<EventSummary {roomId} {room} details={room.details} {reportErrors} />
				{#if layout === 'event'}
					<section class="mt-3 flex flex-col gap-3 rounded-md bg-surface p-3">
						<Title title={pinnedLabel(room)} size="Medium" />
						<EventPinned {roomId} {room} {reportErrors} {seen} onJump={jumpToMessage} />
					</section>
				{/if}
			</div>
			<div
				bind:this={chatPanel}
				id="event-page-panel-chat"
				role="tabpanel"
				aria-labelledby="event-page-tab-chat"
				class="relative flex w-full shrink-0 snap-start snap-always flex-col"
			>
				<EventChat bind:this={chat} {roomId} {room} {reportErrors} {seen} />
				{#if layout === 'popup'}
					<!-- Floats over the messages' top-right corner. -->
					<div class="absolute top-3 right-3 z-10">
						<Button
							variant="pill"
							onClick={() => pinsSheet?.open()}
							ariaLabel={pinnedLabel(room) + (newPins ? ' (new pins)' : '')}
							class="p-2 text-accent-primary shadow-md"
						>
							<Pin class="h-5 w-5" />
						</Button>
						{#if newPins}
							<span
								class="pointer-events-none absolute top-0 right-0 h-2.5 w-2.5 rounded-full bg-accent-glow ring-2 ring-surface"
								aria-hidden="true"
							></span>
						{/if}
					</div>
				{/if}
			</div>
			{#if layout === 'tab'}
				<div
					id="event-page-panel-pinned"
					role="tabpanel"
					aria-labelledby="event-page-tab-pinned"
					class="w-full shrink-0 snap-start snap-always overflow-y-auto pb-3"
				>
					<div class="flex min-h-full flex-col rounded-md bg-surface p-3">
						<EventPinned {roomId} {room} {reportErrors} {seen} onJump={jumpToMessage} />
					</div>
				</div>
			{/if}
		</div>
		{#if layout === 'popup'}
			<Sheet bind:this={pinsSheet} title={pinnedLabel(room)}>
				<div class="flex flex-col p-4">
					<EventPinned {roomId} {room} {reportErrors} {seen} onJump={jumpToMessage} />
				</div>
			</Sheet>
		{/if}
	{/if}
</div>
