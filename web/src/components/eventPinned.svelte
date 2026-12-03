<script lang="ts">
	import { setPinned, type EventRoom, type ReportErrors } from '../lib/eventRoom.svelte.ts';
	import { addPollAnswer, endPoll, votePoll } from '../lib/polls.ts';
	import type { SeenPins } from '../lib/seenPins.svelte.ts';
	import { pluginForMsgtype } from '../plugins/registry.ts';
	import ChatPoll from './chatPoll.svelte';
	import PinnedList from './pinnedList.svelte';
	import PluginMessage from './pluginMessage.svelte';

	/**
	 * An event's pinned messages, with polls and bring-lists working as in the
	 * chat. While they're on screen, every pin counts as seen.
	 */
	let {
		roomId,
		room,
		reportErrors,
		seen,
		onJump
	}: {
		roomId: string;
		room: EventRoom;
		reportErrors: ReportErrors;
		seen: SeenPins;
		/** "Jump to message": shows it in the chat. */
		onJump: (id: string) => void;
	} = $props();

	let root = $state<HTMLElement>();
	let onScreen = $state(false);
	$effect(() => {
		if (!root) return;
		const observer = new IntersectionObserver(([entry]) => (onScreen = entry.isIntersecting));
		observer.observe(root);
		return () => observer.disconnect();
	});

	// Only the current pins are kept, so the list doesn't grow.
	$effect(() => {
		if (onScreen && seen.hasNew(room.pinned)) seen.set(room.pinned.map((m) => m.id));
	});
</script>

{#snippet widget(message: (typeof room.pinned)[number])}
	{#if message.poll}
		<ChatPoll
			poll={message.poll}
			onVote={(answerIds) => reportErrors(() => votePoll(roomId, message.id, answerIds))}
			onEndPoll={() => reportErrors(() => endPoll(roomId, message.id))}
			onAddAnswer={room.messages.some((m) => m.id === message.id && m.state === 'sent')
				? async (text) => {
						// Only offered for a poll in the loaded chat, whose copy has its edits.
						// Errors are shown on the page, then rejected again, so the field stays open.
						const run = addPollAnswer(roomId, message.id, text);
						await reportErrors(() => run);
						await run;
					}
				: undefined}
		/>
	{:else if message.custom && pluginForMsgtype(message.custom.msgtype)}
		<PluginMessage {roomId} {room} {message} openedAt={null} {reportErrors} />
	{:else}
		<!-- A plugin this app doesn't have: its text, as in the chat. -->
		<p class="rounded-md border border-default bg-canvas px-4 py-2 break-words whitespace-pre-line">
			{message.body}
		</p>
	{/if}
{/snippet}

<div bind:this={root} class="flex flex-1 flex-col">
	<PinnedList
		pinned={room.pinned}
		{onJump}
		onUnpin={room.canPin ? (id) => reportErrors(() => setPinned(roomId, id, false)) : undefined}
		{widget}
	/>
</div>
