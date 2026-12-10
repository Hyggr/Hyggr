<script lang="ts">
	import { UserError } from '../lib/errors.ts';
	import { tick } from 'svelte';
	import {
		deleteMessage,
		loadOlder,
		resendMessage,
		setPinned,
		type ChatMessage as Message,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { addPollAnswer, endPoll, votePoll } from '../lib/polls.ts';
	import type { SeenPins } from '../lib/seenPins.svelte.ts';
	import ChatMessage from './chatMessage.svelte';
	import { PLUGINS, pluginForMsgtype } from '../plugins/registry.ts';
	import MessageComposer from './messageComposer.svelte';
	import PluginMessage from './pluginMessage.svelte';

	/** The event's chat: the messages and the bar to write in. */
	let {
		roomId,
		room,
		reportErrors,
		seen
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors; seen: SeenPins } = $props();

	// When the chat opened this event, by this device's clock: messages sent
	// after it arrived while it was open (see MessageProps.live).
	const openedAt = $derived.by(() => (void roomId, Date.now()));

	let chat = $state<HTMLElement>();
	// Stick to the newest message unless the user has scrolled up to read.
	let atBottom = true;

	const messages = $derived(room.messages);

	$effect(() => {
		void messages.length;
		if (!atBottom || !chat) return;
		tick().then(() => chat && (chat.scrollTop = chat.scrollHeight));
	});

	async function togglePin(message: Message) {
		// A pin of your own isn't news to you.
		const pinning = !message.pinned;
		if (pinning) seen.set([...seen.ids, message.id]);
		await reportErrors(async () => {
			try {
				await setPinned(roomId, message.id, pinning);
			} catch (err) {
				// Not pinned after all: a later pin by someone else is news.
				if (pinning) seen.set(seen.ids.filter((id) => id !== message.id));
				throw err;
			}
		});
	}

	function onScroll() {
		if (!chat) return;
		atBottom = chat.scrollHeight - chat.scrollTop - chat.clientHeight < 40;
		loadOlderIfNeeded();
	}

	// Loads older messages at the top of the chat, and while it's too short to
	// scroll, e.g. when the newest events are mostly RSVPs and other
	// non-messages. A load that works checks again; one that fails ends it.
	function loadOlderIfNeeded() {
		if (!chat || !room.hasOlder || room.loadingOlder || jumping) return;
		if (chat.scrollTop >= 40 && chat.scrollHeight > chat.clientHeight) return;
		older().then((loaded) => loaded && requestAnimationFrame(loadOlderIfNeeded));
	}

	$effect(() => {
		void messages.length;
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

	/**
	 * Loads a page of older messages, keeping the same ones in view, or waits
	 * for the one loading. Returns whether it worked; a failure is reported.
	 */
	function older(): Promise<boolean> {
		loadingOlder ??= (async () => {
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
			if (!chat) return false;
			chat.scrollTop = chat.scrollHeight - fromBottom;
			return true;
		})().finally(() => (loadingOlder = null));
		return loadingOlder;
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

	/** Shows a message, e.g. a pinned one, in the chat. */
	export async function jumpTo(id: string) {
		// A load still going would move the chat in the middle of the scroll.
		await loadingOlder;
		if (!chat) return;
		const find = () => {
			// A message that can't be decrypted shows as part of its run's line.
			const shown = undecryptableRuns.get(id)?.start ?? id;
			return [...chat!.querySelectorAll<HTMLElement>('[data-message-id]')].find(
				(el) => el.dataset.messageId === shown
			);
		};
		let el = find();
		for (let i = 0; !el && room.hasOlder && i < JUMP_PAGES; i++) {
			if (!(await older())) return;
			el = find();
		}
		if (!el) {
			await reportErrors(async () => {
				throw new UserError('That message is too far back in the chat to show.');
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

	/**
	 * Show the sender's name only above the first of consecutive messages from
	 * them. A notice in between starts a new run.
	 */
	function showSender(i: number) {
		const m = messages[i];
		const before = messages[i - 1];
		return (
			!m.own &&
			(!before ||
				before.notice !== undefined ||
				before.undecryptable ||
				before.senderId !== m.senderId)
		);
	}

	/**
	 * Messages in a row that this device can't decrypt share one line. Maps each
	 * of them to its run: the first message's id and how many there are.
	 */
	const undecryptableRuns = $derived.by(() => {
		const runs = new Map<string, { start: string; count: number }>();
		let run: { start: string; count: number } | null = null;
		for (const m of messages) {
			if (!m.undecryptable) {
				run = null;
				continue;
			}
			run ??= { start: m.id, count: 0 };
			run.count++;
			runs.set(m.id, run);
		}
		return runs;
	});
</script>

<section
	class="flex min-h-64 flex-1 flex-col overflow-hidden rounded-t-md border border-default bg-surface"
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
			{#if message.undecryptable}
				{@const { start, count } = undecryptableRuns.get(message.id)!}
				{#if start === message.id}
					<li data-message-id={message.id} class="text-center text-body-sm text-secondary">
						🔒 {count === 1 ? "1 message you can't read" : `${count} messages you can't read`}
					</li>
				{/if}
			{:else if message.notice && !message.notice.parentId}
				<!-- E.g. a change to the place, which may be a long link: it wraps rather than widening the chat. -->
				<li
					data-message-id={message.id}
					class={[
						'text-center text-body-sm wrap-break-word text-secondary',
						message.state === 'sending' && 'opacity-60',
						highlighted === message.id && 'rounded-md outline-2 outline-accent-primary'
					]}
				>
					{message.own ? 'You' : message.senderName}
					{message.body}
				</li>
			{:else if message.notice?.parentId}
				{@const parentId = message.notice.parentId}
				<li data-message-id={message.id} class="flex justify-center">
					<button
						type="button"
						onclick={() => jumpTo(parentId)}
						class={[
							'rounded-full px-3 py-1 text-body-sm text-secondary hover:bg-subtle hover:text-primary',
							message.state === 'sending' && 'opacity-60'
						]}
					>
						{message.own ? 'You' : message.senderName}
						{message.body} · <span class="underline">Show</span>
					</button>
				</li>
			{:else}
				{@const plugin = message.custom && pluginForMsgtype(message.custom.msgtype)}
				{#snippet pluginMessage()}
					<PluginMessage {roomId} {room} {message} {openedAt} {reportErrors} />
				{/snippet}
				<ChatMessage
					content={plugin ? pluginMessage : undefined}
					{message}
					showSender={showSender(i)}
					highlighted={highlighted === message.id}
					onRetry={() => reportErrors(() => resendMessage(roomId, message.id))}
					onTogglePin={room.canPin ? () => togglePin(message) : undefined}
					onDelete={message.state === 'sent' &&
					(message.own ? room.canDeleteOwnMessages : room.canDeleteOthersMessages)
						? () => reportErrors(() => deleteMessage(roomId, message.id))
						: undefined}
					onVote={(answerIds) => reportErrors(() => votePoll(roomId, message.id, answerIds))}
					onEndPoll={() => reportErrors(() => endPoll(roomId, message.id))}
					onAddAnswer={(text) => addPollAnswer(roomId, message.id, text)}
				/>
			{/if}
		{/each}
	</ol>

	<MessageComposer {roomId} {reportErrors} plugins={PLUGINS} onSend={() => (atBottom = true)} />
</section>
