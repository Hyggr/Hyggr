<script lang="ts">
	import { tick } from 'svelte';
	import {
		loadOlder,
		resendMessage,
		setPinned,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { endPoll, votePoll } from '../lib/polls.ts';
	import { sendRelated } from '../lib/relations.ts';
	import ChatMessage from './chatMessage.svelte';
	import { instance, loadInstance } from '../lib/instance.svelte.ts';
	import { availablePlugins, pluginForMsgtype } from '../plugins/registry.ts';
	import MessageComposer from './messageComposer.svelte';
	import PinnedMessages from './pinnedMessages.svelte';

	/** The event's chat: pinned messages, the messages, and the bar to write in. */
	let {
		roomId,
		room,
		reportErrors
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors } = $props();

	// Plugins that are on: offered by this instance and turned on for the event.
	$effect(() => {
		loadInstance();
	});
	const activePlugins = $derived(
		instance.disabledPlugins
			? availablePlugins(instance.disabledPlugins).filter((p) => room.plugins.includes(p.id))
			: []
	);

	// When the chat opened this event, by this device's clock: messages sent
	// after it arrived while it was open (see MessageProps.live).
	const openedAt = $derived.by(() => (void roomId, Date.now()));

	/** Sends a plugin's follow-up, showing an error on the page if it fails. */
	async function sendFollowUp(
		parentId: string,
		msgtype: string,
		type: string,
		content: Record<string, unknown>
	) {
		let failed: unknown = null;
		await reportErrors(async () => {
			try {
				await sendRelated(roomId, parentId, msgtype, type, content);
			} catch (err) {
				failed = err;
				throw err;
			}
		});
		if (failed) throw failed;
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

	function onScroll() {
		if (!chat) return;
		atBottom = chat.scrollHeight - chat.scrollTop - chat.clientHeight < 40;
		if (chat.scrollTop < 40 && room.hasOlder && !room.loadingOlder && !jumping) older();
	}

	async function older() {
		if (!chat) return;
		// Keep the same messages in view as older ones are added above.
		const fromBottom = chat.scrollHeight - chat.scrollTop;
		await reportErrors(() => loadOlder(room, roomId));
		await tick();
		chat.scrollTop = chat.scrollHeight - fromBottom;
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
		const find = () =>
			[...chat!.querySelectorAll<HTMLElement>('[data-message-id]')].find(
				(el) => el.dataset.messageId === id
			);
		let el = find();
		for (let i = 0; !el && room.hasOlder && i < JUMP_PAGES; i++) {
			await older();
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

<section
	class="flex min-h-64 flex-1 flex-col overflow-hidden rounded-md border border-default bg-surface"
>
	<PinnedMessages
		pinned={room.pinned}
		onJump={jumpTo}
		onUnpin={room.canPin ? (id) => reportErrors(() => setPinned(roomId, id, false)) : undefined}
	/>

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
			<!-- A plugin's message, e.g. a wheel. Shown also when the plugin is off, just inactive. -->
			{#snippet pluginMessage()}
				{#if plugin}
					<plugin.Message
						{roomId}
						{message}
						{reportErrors}
						active={activePlugins.includes(plugin)}
						send={activePlugins.includes(plugin) && message.state === 'sent'
							? (type, content) => sendFollowUp(message.id, plugin.msgtype, type, content)
							: undefined}
						live={message.localTs > openedAt}
					/>
				{/if}
			{/snippet}
			<ChatMessage
				content={plugin ? pluginMessage : undefined}
				{message}
				showSender={showSender(i)}
				highlighted={highlighted === message.id}
				onRetry={() => reportErrors(() => resendMessage(roomId, message.id))}
				onTogglePin={room.canPin
					? () => reportErrors(() => setPinned(roomId, message.id, !message.pinned))
					: undefined}
				onVote={(answerId) => reportErrors(() => votePoll(roomId, message.id, answerId))}
				onEndPoll={() => reportErrors(() => endPoll(roomId, message.id))}
			/>
		{/each}
	</ol>

	<MessageComposer
		{roomId}
		{reportErrors}
		plugins={activePlugins}
		onSend={() => (atBottom = true)}
	/>
</section>
