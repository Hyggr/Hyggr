<script lang="ts">
	import { tick } from 'svelte';
	import {
		loadOlder,
		participants,
		resendMessage,
		setPinned,
		updateDetails,
		type ChatMessage as Message,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { endPoll, votePoll } from '../lib/polls.ts';
	import { sendRelated } from '../lib/relations.ts';
	import ChatMessage from './chatMessage.svelte';
	import ChatPoll from './chatPoll.svelte';
	import { PLUGINS, pluginForMsgtype } from '../plugins/registry.ts';
	import MessageComposer from './messageComposer.svelte';
	import PinnedList from './pinnedList.svelte';
	import Tabs from './tabs.svelte';

	/**
	 * The event's chat, in two tabs: Chat (the messages and the bar to write
	 * in) and Pinned (the pinned messages, polls and bring-lists working as in
	 * the chat).
	 */
	let {
		roomId,
		room,
		reportErrors
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors } = $props();

	const pluginEvent = $derived({
		details: room.details,
		myUserId: room.myUserId,
		participants: participants(room)
	});

	// When the chat opened this event, by this device's clock: messages sent
	// after it arrived while it was open (see MessageProps.live).
	const openedAt = $derived.by(() => (void roomId, Date.now()));

	/**
	 * Runs a plugin's action, showing an error on the page if it fails and
	 * then rejecting, so the plugin knows too.
	 */
	async function reported(action: () => Promise<void>) {
		const run = action();
		await reportErrors(() => run);
		// Awaiting it again rethrows whatever it was rejected with.
		await run;
	}

	let chat = $state<HTMLElement>();
	// Stick to the newest message unless the user has scrolled up to read.
	let atBottom = true;

	const messages = $derived(room.messages);

	$effect(() => {
		void messages.length;
		if (!atBottom || !chat) return;
		tick().then(() => chat && (chat.scrollTop = chat.scrollHeight));
	});

	// The open tab. The chat stays in the page while Pinned is open, but hidden,
	// which loses its scroll position: it's kept here and put back on return.
	let tab = $state<'chat' | 'pinned'>('chat');
	let chatScroll = 0;

	async function selectTab(next: string) {
		if (next === tab || (next !== 'chat' && next !== 'pinned')) return;
		if (tab === 'chat') leftChatAt = Date.now();
		tab = next;
		if (next !== 'chat') return;
		await tick();
		if (chat) chat.scrollTop = atBottom ? chat.scrollHeight : chatScroll;
	}

	// The Chat tab's dot: messages from others that arrived since you switched to Pinned.
	let leftChatAt = $state(0);
	const unreadChat = $derived(
		tab !== 'chat' && messages.some((m) => !m.own && m.localTs > leftChatAt)
	);

	// The Pinned tab's dot: pins you haven't seen on the Pinned tab yet. Kept
	// per event on this device, so it stays after reloading.
	const seenKey = $derived(`hyggr:seen-pins:${roomId}`);
	let seenPins = $derived(readSeen(seenKey));
	const newPins = $derived(tab !== 'pinned' && room.pinned.some((m) => !seenPins.includes(m.id)));

	function readSeen(key: string): string[] {
		try {
			const ids: unknown = JSON.parse(localStorage.getItem(key) ?? '[]');
			return Array.isArray(ids) ? ids.filter((id) => typeof id === 'string') : [];
		} catch {
			// No storage (e.g. a private window): every pin counts as new.
			return [];
		}
	}

	function markSeen(ids: string[]) {
		seenPins = ids;
		try {
			localStorage.setItem(seenKey, JSON.stringify(ids));
		} catch {
			// No storage: only remembered until the page closes.
		}
	}

	// Looking at the Pinned tab sees all of them. Only the current pins are
	// kept, so the list doesn't grow.
	$effect(() => {
		const ids = room.pinned.map((m) => m.id);
		if (tab === 'pinned' && ids.some((id) => !seenPins.includes(id))) markSeen(ids);
	});

	async function togglePin(message: Message) {
		// A pin of your own isn't news to you.
		const pinning = !message.pinned;
		if (pinning) markSeen([...seenPins, message.id]);
		await reportErrors(async () => {
			try {
				await setPinned(roomId, message.id, pinning);
			} catch (err) {
				// Not pinned after all: a later pin by someone else is news.
				if (pinning) markSeen(seenPins.filter((id) => id !== message.id));
				throw err;
			}
		});
	}

	async function jumpFromPinned(id: string) {
		await selectTab('chat');
		await jumpTo(id);
	}

	function onScroll() {
		// Hidden (on the Pinned tab), the chat reads as scrolled to the top.
		if (!chat || tab !== 'chat') return;
		chatScroll = chat.scrollTop;
		atBottom = chat.scrollHeight - chat.scrollTop - chat.clientHeight < 40;
		loadOlderIfNeeded();
	}

	// Loads older messages at the top of the chat, and while it's too short to
	// scroll, e.g. when the newest events are mostly RSVPs and other
	// non-messages. A load that works checks again; one that fails ends it.
	function loadOlderIfNeeded() {
		if (!chat || tab !== 'chat' || !room.hasOlder || room.loadingOlder || jumping) return;
		if (chat.scrollTop >= 40 && chat.scrollHeight > chat.clientHeight) return;
		older().then((loaded) => loaded && requestAnimationFrame(loadOlderIfNeeded));
	}

	$effect(() => {
		void messages.length;
		void tab;
		tick().then(loadOlderIfNeeded);
	});

	// The chat can also grow taller than its messages, e.g. when the phone turns.
	$effect(() => {
		if (!chat) return;
		const observer = new ResizeObserver(loadOlderIfNeeded);
		observer.observe(chat);
		return () => observer.disconnect();
	});

	// The page of older messages being loaded, until it's in view.
	let loadingOlder: Promise<boolean> | null = null;

	/** Loads a page of older messages, keeping the same ones in view. Returns whether it worked. */
	function older(): Promise<boolean> {
		loadingOlder ??= keepingView().finally(() => (loadingOlder = null));
		return loadingOlder;
	}

	async function keepingView(): Promise<boolean> {
		if (!chat) return false;
		const fromBottom = chat.scrollHeight - chat.scrollTop;
		try {
			await loadOlder(room, roomId);
		} catch (e) {
			// Reported only once it fails, so an error already shown stays while it loads.
			await reportErrors(async () => {
				throw e;
			});
			return false;
		}
		await tick();
		// The chat may have closed while it loaded.
		if (!chat) return false;
		chat.scrollTop = chat.scrollHeight - fromBottom;
		return true;
	}

	// Jumping to a pinned message: scroll it to the middle of the chat and
	// outline it for a moment. Older pins may not be loaded yet, so load older
	// messages until it turns up, up to a limit.
	const JUMP_PAGES = 10;
	let highlighted = $state<string | null>(null);
	let highlightTimer: ReturnType<typeof setTimeout> | undefined;
	// While the jump scrolls, don't load older messages on reaching the top:
	// they would shift the chat and stop the scroll short.
	let jumping = false;
	let jumpTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => {
		clearTimeout(highlightTimer);
		clearTimeout(jumpTimer);
	});

	async function jumpTo(id: string) {
		if (!chat) return;
		// A load still going would move the chat in the middle of the scroll.
		if (loadingOlder) await loadingOlder;
		if (!chat) return;
		const find = () =>
			[...chat!.querySelectorAll<HTMLElement>('[data-message-id]')].find(
				(el) => el.dataset.messageId === id
			);
		let el = find();
		for (let i = 0; !el && room.hasOlder && i < JUMP_PAGES; i++) {
			// It already reported why.
			if (!(await older())) return;
			el = find();
		}
		if (!el) {
			await reportErrors(async () => {
				throw new Error('That message is too far back in the chat to show.');
			});
			return;
		}
		const c = chat.getBoundingClientRect();
		const m = el.getBoundingClientRect();
		jumping = true;
		clearTimeout(jumpTimer);
		jumpTimer = setTimeout(() => (jumping = false), 1000);
		chat.scrollTo({
			top: chat.scrollTop + m.top - c.top - (chat.clientHeight - m.height) / 2,
			behavior: 'smooth'
		});
		highlighted = id;
		clearTimeout(highlightTimer);
		highlightTimer = setTimeout(() => (highlighted = null), 2000);
	}

	/** Show the sender's name only above the first of consecutive messages from them. */
	function showSender(i: number) {
		const m = messages[i];
		return !m.own && messages[i - 1]?.senderId !== m.senderId;
	}
</script>

<!-- A plugin's message, e.g. a wheel or a bring-list. -->
{#snippet pluginWidget(message: Message, live: boolean)}
	{@const plugin = message.custom && pluginForMsgtype(message.custom.msgtype)}
	{#if plugin}
		<plugin.Message
			{roomId}
			{message}
			event={pluginEvent}
			setDetails={room.canEdit
				? (changes) => reported(() => updateDetails(roomId, changes))
				: undefined}
			{reportErrors}
			send={message.state === 'sent'
				? (type, content) =>
						reported(() => sendRelated(roomId, message.id, plugin.msgtype, type, content))
				: undefined}
			{live}
		/>
	{/if}
{/snippet}

<!-- A pinned poll or plugin message, working the same as in the chat. -->
{#snippet pinnedWidget(message: Message)}
	{#if message.poll}
		<ChatPoll
			poll={message.poll}
			onVote={(answerId) => reportErrors(() => votePoll(roomId, message.id, answerId))}
			onEndPoll={() => reportErrors(() => endPoll(roomId, message.id))}
		/>
	{:else if message.custom && pluginForMsgtype(message.custom.msgtype)}
		{@render pluginWidget(message, false)}
	{:else}
		<!-- A plugin this app doesn't have: its text, as in the chat. -->
		<p class="rounded-md border border-default bg-canvas px-4 py-2 break-words whitespace-pre-line">
			{message.body}
		</p>
	{/if}
{/snippet}

<section
	class="flex min-h-64 flex-1 flex-col overflow-hidden rounded-md border border-default bg-surface"
>
	<div class="px-3 pt-3">
		<Tabs
			id="event-chat"
			label="Event chat"
			bind:selected={() => tab, selectTab}
			tabs={[
				{ id: 'chat', label: 'Chat', dot: unreadChat ? 'new messages' : undefined },
				{
					id: 'pinned',
					label: room.pinned.length ? `Pinned (${room.pinned.length})` : 'Pinned',
					dot: newPins ? 'new pins' : undefined
				}
			]}
		/>
	</div>

	<div
		id="event-chat-panel-pinned"
		role="tabpanel"
		aria-labelledby="event-chat-tab-pinned"
		hidden={tab !== 'pinned'}
		class="flex flex-1 flex-col overflow-y-auto px-4 py-4"
	>
		<PinnedList
			pinned={room.pinned}
			onJump={jumpFromPinned}
			onUnpin={room.canPin ? (id) => reportErrors(() => setPinned(roomId, id, false)) : undefined}
			widget={pinnedWidget}
		/>
	</div>

	<!-- Hidden, not removed, on the Pinned tab, so a half-written message stays. -->
	<div
		id="event-chat-panel-chat"
		role="tabpanel"
		aria-labelledby="event-chat-tab-chat"
		hidden={tab !== 'chat'}
		class="flex min-h-0 flex-1 flex-col"
	>
		<ol
			bind:this={chat}
			onscroll={onScroll}
			class="flex flex-1 flex-col gap-2 overflow-y-auto px-6 py-4"
			aria-label="Messages"
		>
			<!-- Pushes messages to the bottom while the chat is short -->
			<li class="mt-auto" aria-hidden="true"></li>
			{#if room.loadingOlder}
				<li class="text-center text-body-sm text-secondary">Loading older messages…</li>
			{:else if !messages.length}
				<li class="text-center text-secondary">No messages yet. Say hi!</li>
			{/if}
			{#each messages as message, i (message.id)}
				{@const plugin = message.custom && pluginForMsgtype(message.custom.msgtype)}
				{#snippet pluginMessage()}
					{@render pluginWidget(message, message.localTs > openedAt)}
				{/snippet}
				<ChatMessage
					content={plugin ? pluginMessage : undefined}
					{message}
					showSender={showSender(i)}
					highlighted={highlighted === message.id}
					onRetry={() => reportErrors(() => resendMessage(roomId, message.id))}
					onTogglePin={room.canPin ? () => togglePin(message) : undefined}
					onVote={(answerId) => reportErrors(() => votePoll(roomId, message.id, answerId))}
					onEndPoll={() => reportErrors(() => endPoll(roomId, message.id))}
				/>
			{/each}
		</ol>

		<MessageComposer {roomId} {reportErrors} plugins={PLUGINS} onSend={() => (atBottom = true)} />
	</div>
</section>
