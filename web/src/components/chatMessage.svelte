<script lang="ts">
	import { formatTime } from '../lib/format.ts';
	import type { ChatMessage } from '../lib/eventRoom.svelte.ts';

	let {
		message,
		showSender = false,
		onRetry
	}: {
		message: ChatMessage;
		/** Show the name above the bubble (the first of a run from one person). */
		showSender?: boolean;
		/** Called when a message that failed to send is tapped. */
		onRetry?: () => void;
	} = $props();
</script>

<li class={'flex flex-col ' + (message.own ? 'items-end' : 'items-start')}>
	{#if showSender && !message.own}
		<span class="mt-3 mb-1 font-bold">{message.senderName}</span>
	{/if}
	<p
		title={formatTime(message.ts)}
		class={'max-w-[80%] rounded-lg px-4 py-2 font-semibold break-words whitespace-pre-line ' +
			(message.own
				? 'bg-accent-primary text-on-accent'
				: 'border border-default bg-canvas text-primary') +
			(message.state === 'sending' ? ' opacity-60' : '')}
	>
		{message.body}
	</p>
	{#if message.state === 'failed'}
		<button type="button" onclick={onRetry} class="mt-1 text-xs text-cant-go underline">
			Not sent. Tap to retry
		</button>
	{/if}
</li>
