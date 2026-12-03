<script lang="ts">
	import Send from '@iconify-svelte/akar-icons/send';
	import AlignLeft from '@iconify-svelte/akar-icons/align-left';
	import { sendMessage, type ReportErrors } from '../lib/eventRoom.svelte.ts';
	import { startPoll } from '../lib/polls.ts';
	import type { Plugin } from '../plugins/types.ts';
	import ChatActions, { type ChatAction } from './chatActions.svelte';
	import CreatePoll from './createPoll.svelte';

	/** The bar below the chat: the + menu, the message box and Send. */
	let {
		roomId,
		reportErrors,
		plugins = [],
		onSend
	}: {
		roomId: string;
		reportErrors: ReportErrors;
		/** The plugins turned on for the event: each adds an entry to the + menu. */
		plugins?: Plugin[];
		/** Called as something is sent, so the chat can scroll down to it. */
		onSend?: () => void;
	} = $props();

	let draft = $state('');
	let createPoll = $state<CreatePoll>();

	// Each plugin's sheet for creating its message, by plugin ID.
	const sheets: Record<string, { open: () => void } | undefined> = $state({});

	// What the + offers: a poll, and an entry for each plugin that is on.
	const actions: ChatAction[] = $derived([
		{ label: 'Poll', icon: AlignLeft, onSelect: () => createPoll?.open() },
		...plugins.map((p) => ({ label: p.name, icon: p.icon, onSelect: () => sheets[p.id]?.open() }))
	]);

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
	<!-- Kept from taking the focus, so the keyboard stays open after sending
	     (Safari on iPhone closes it when the message box loses focus). -->
	<button
		type="submit"
		disabled={!draft.trim()}
		onpointerdown={(e) => e.preventDefault()}
		aria-label="Send"
		class="text-accent-primary disabled:opacity-40"
	>
		<Send class="h-6 w-6" />
	</button>
</form>
<CreatePoll
	bind:this={createPoll}
	onCreate={async (question, answers, multiple) => {
		onSend?.();
		await startPoll(roomId, question, answers, multiple);
	}}
/>
{#each plugins as plugin (plugin.id)}
	<plugin.Create bind:this={sheets[plugin.id]} {roomId} onSend={() => onSend?.()} />
{/each}
