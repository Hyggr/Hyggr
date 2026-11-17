<script lang="ts">
	import type { PinnedMessage } from '../lib/eventRoom.svelte.ts';

	/** Newest pin first. Shows nothing when there are none. */
	let { pinned }: { pinned: PinnedMessage[] } = $props();
</script>

{#if pinned.length}
	<div class="flex items-center gap-4 border-b border-default bg-subtle px-4 py-3 text-sm">
		<span aria-hidden="true">📍</span>
		<div class="flex min-w-0 flex-col gap-1">
			<span class="font-bold">
				{pinned.length}
				{pinned.length === 1 ? 'pinned message' : 'pinned messages'}
			</span>
			<span class="truncate">{pinned[0].senderName}: {pinned[0].body}</span>
		</div>
	</div>
{/if}
