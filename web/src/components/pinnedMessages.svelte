<script lang="ts">
	import Pin from '@iconify-svelte/akar-icons/pin';
	import type { PinnedMessage } from '../lib/eventRoom.svelte.ts';

	let {
		pinned,
		onUnpin
	}: {
		/** Newest pin first. Shows nothing when there are none. */
		pinned: PinnedMessage[];
		/** Given when you may unpin: shows an Unpin button for the newest pin. */
		onUnpin?: (id: string) => void;
	} = $props();
</script>

{#if pinned.length}
	<div class="flex items-center gap-4 border-b border-default bg-subtle px-4 py-3 text-sm">
		<Pin class="h-5 w-5 shrink-0 text-accent-primary" aria-hidden="true" />
		<div class="flex min-w-0 flex-1 flex-col gap-1">
			<span class="font-bold">
				{pinned.length}
				{pinned.length === 1 ? 'pinned message' : 'pinned messages'}
			</span>
			<span class="truncate">{pinned[0].senderName}: {pinned[0].body}</span>
		</div>
		{#if onUnpin}
			<button
				type="button"
				onclick={() => onUnpin(pinned[0].id)}
				class="shrink-0 rounded-full border border-default bg-surface px-3 font-semibold"
			>
				Unpin
			</button>
		{/if}
	</div>
{/if}
