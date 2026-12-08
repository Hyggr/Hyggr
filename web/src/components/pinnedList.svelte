<script lang="ts">
	import Pin from '@iconify-svelte/akar-icons/pin';
	import type { Snippet } from 'svelte';
	import { formatTime } from '../lib/format.ts';
	import type { ChatMessage } from '../lib/eventRoom.svelte.ts';
	import Button from './button.svelte';

	/**
	 * An event's pinned messages, newest pin first. A poll or a plugin's
	 * message (e.g. a bring-list) shows as itself through `widget`, so it
	 * works here just like in the chat.
	 */
	let {
		pinned,
		onJump,
		onUnpin,
		widget
	}: {
		pinned: ChatMessage[];
		/** "Jump to message": shows it in the chat. */
		onJump: (id: string) => void;
		/** Given when you may unpin: each pin gets an Unpin button. */
		onUnpin?: (id: string) => void;
		/** Shows a poll or plugin message, the same as in the chat. Text messages show their text. */
		widget?: Snippet<[ChatMessage]>;
	} = $props();
</script>

{#if !pinned.length}
	<div class="flex items-start gap-2 text-body-sm text-secondary">
		<Pin class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
		<p>
			{onUnpin
				? 'Pin what the chat agrees on to show it here: long press a message (or right click it) and choose Pin message.'
				: 'The organisers pin what the chat agrees on here, e.g. a bring list or a poll.'}
		</p>
	</div>
{:else}
	<ul class="flex flex-col gap-6" aria-label="Pinned messages">
		{#each pinned as message (message.id)}
			<li class="flex flex-col gap-2">
				<p class="text-body-sm text-secondary">
					<span class="font-bold text-primary">{message.senderName}</span>
					{#if message.ts}· {formatTime(message.ts)}{/if}
				</p>
				{#if message.undecryptable}
					<p class="text-body-sm text-secondary">🔒 You can't read this message</p>
				{:else if widget && (message.poll || message.custom)}
					{@render widget(message)}
				{:else}
					<p
						class="rounded-md border border-default bg-canvas px-4 py-2 break-words whitespace-pre-line"
					>
						{message.body}
					</p>
				{/if}
				<div class="flex items-center justify-between gap-4">
					{#if !message.undecryptable}
						<Button variant="link" name="Jump to message" onClick={() => onJump(message.id)} />
					{:else}
						<!-- Nothing to show in the chat; keeps Unpin on the right -->
						<span></span>
					{/if}
					{#if onUnpin}
						<Button variant="mutedLink" name="Unpin" onClick={() => onUnpin(message.id)} />
					{/if}
				</div>
			</li>
		{/each}
	</ul>
{/if}
