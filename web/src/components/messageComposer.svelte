<script lang="ts">
	import Send from '@iconify-svelte/akar-icons/send';
	import StatisticUp from '@iconify-svelte/akar-icons/statistic-up';
	import { sendMessage, type ReportErrors } from '../lib/eventRoom.svelte.ts';
	import { startPoll } from '../lib/polls.ts';
	import ChatActions, { type ChatAction } from './chatActions.svelte';
	import CreatePoll from './createPoll.svelte';

	/** The bar below the chat: the + menu, the message box and Send. */
	let {
		roomId,
		reportErrors,
		onSend
	}: {
		roomId: string;
		reportErrors: ReportErrors;
		/** Called as something is sent, so the chat can scroll down to it. */
		onSend?: () => void;
	} = $props();

	let draft = $state('');
	let createPoll = $state<CreatePoll>();

	// What the + offers. A location pin, a route or a doodle go here too.
	const actions: ChatAction[] = [
		{ label: 'Poll', icon: StatisticUp, onSelect: () => createPoll?.open() }
	];

	async function send(e: SubmitEvent) {
		e.preventDefault();
		const body = draft.trim();
		if (!body) return;
		draft = '';
		onSend?.();
		// The message shows up at once as "sending"; a failure is shown on it.
		await reportErrors(() => sendMessage(roomId, body)).catch(() => {});
	}
</script>

<form onsubmit={send} class="flex items-center gap-2 p-3">
	<ChatActions {actions} />
	<input
		bind:value={draft}
		placeholder="Write something..."
		aria-label="Message"
		maxlength="4000"
		class="min-w-0 flex-1 rounded-md border border-default bg-subtle px-3 py-2 text-body placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary"
	/>
	<button
		type="submit"
		disabled={!draft.trim()}
		aria-label="Send"
		class="text-accent-primary disabled:opacity-40"
	>
		<Send class="h-6 w-6" />
	</button>
</form>
<CreatePoll
	bind:this={createPoll}
	onCreate={async (question, answers) => {
		onSend?.();
		await startPoll(roomId, question, answers);
	}}
/>
