<script lang="ts">
	import { formatTime } from '../lib/format.ts';
	import type { ChatMessage } from '../lib/eventRoom.svelte.ts';

	let {
		message,
		showSender = false,
		onRetry,
		onTogglePin
	}: {
		message: ChatMessage;
		/** Show the name above the bubble (the first of a run from one person). */
		showSender?: boolean;
		/** Called when a message that failed to send is tapped. */
		onRetry?: () => void;
		/** Given when you may pin: tapping the message then offers to pin or unpin it. */
		onTogglePin?: () => void;
	} = $props();

	let showActions = $state(false);
	const canPin = $derived(!!onTogglePin && message.state === 'sent');

	const bubbleClass = $derived(
		'max-w-[80%] rounded-lg px-4 py-2 text-left font-semibold break-words whitespace-pre-line ' +
			(message.own
				? 'bg-accent-primary text-on-accent'
				: 'border border-default bg-canvas text-primary') +
			(message.state === 'sending' ? ' opacity-60' : '')
	);
</script>

<li class={'flex flex-col ' + (message.own ? 'items-end' : 'items-start')}>
	{#if showSender && !message.own}
		<span class="mt-3 mb-1 font-bold">{message.senderName}</span>
	{/if}
	{#if canPin}
		<button
			type="button"
			title={formatTime(message.ts)}
			aria-expanded={showActions}
			onclick={() => (showActions = !showActions)}
			class={bubbleClass}
		>
			{message.body}
		</button>
	{:else}
		<p title={formatTime(message.ts)} class={bubbleClass}>
			{message.body}
		</p>
	{/if}
	{#if message.pinned}
		<span class="mt-1 text-xs text-secondary">📍 Pinned</span>
	{/if}
	{#if canPin && showActions}
		<button
			type="button"
			onclick={() => {
				showActions = false;
				onTogglePin?.();
			}}
			class="mt-1 rounded-full border border-default bg-surface px-3 text-sm font-semibold"
		>
			{message.pinned ? 'Unpin' : 'Pin'}
		</button>
	{/if}
	{#if message.state === 'failed'}
		<button type="button" onclick={onRetry} class="mt-1 text-xs text-cant-go underline">
			Not sent. Tap to retry
		</button>
	{/if}
</li>
