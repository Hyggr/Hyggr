<script lang="ts">
	import ChevronRight from '@iconify-svelte/akar-icons/chevron-right';
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Pin from '@iconify-svelte/akar-icons/pin';
	import { formatTime } from '../lib/format.ts';
	import type { PinnedMessage } from '../lib/eventRoom.svelte.ts';

	let {
		pinned,
		onJump,
		onUnpin
	}: {
		/** Newest pin first. Shows nothing when there are none. */
		pinned: PinnedMessage[];
		/** Tapping a pin in the list closes it and calls this to show the message in the chat. */
		onJump: (id: string) => void;
		/** Given when you may unpin: each pin in the list gets an Unpin button. */
		onUnpin?: (id: string) => void;
	} = $props();

	// The list of all pins: a modal <dialog> styled as a sheet from the bottom.
	// The browser traps focus in it and closes it on Escape.
	let sheet = $state<HTMLDialogElement>();

	function close() {
		sheet?.close();
	}

	function jump(id: string) {
		close();
		onJump(id);
	}

	// Tapping the dimmed backdrop: the click lands on the <dialog> itself, as
	// the content inside fills it.
	function onSheetClick(e: MouseEvent) {
		if (e.target === sheet) close();
	}

	// Unpinning the last one leaves nothing to list.
	$effect(() => {
		if (!pinned.length) close();
	});
</script>

{#if pinned.length}
	<button
		type="button"
		onclick={() => sheet?.showModal()}
		aria-haspopup="dialog"
		class="flex w-full items-center gap-4 border-b border-default bg-subtle px-4 py-3 text-left text-body-sm hover:bg-canvas focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent-primary"
	>
		<Pin class="h-5 w-5 shrink-0 text-accent-primary" aria-hidden="true" />
		<span class="flex min-w-0 flex-1 flex-col gap-1">
			<span class="text-label-sm">
				{pinned.length}
				{pinned.length === 1 ? 'pinned message' : 'pinned messages'}
			</span>
			<span class="truncate">{pinned[0].senderName}: {pinned[0].body}</span>
		</span>
		<ChevronRight class="h-4 w-4 shrink-0 text-secondary" aria-hidden="true" />
	</button>
{/if}

<dialog
	bind:this={sheet}
	onclick={onSheetClick}
	aria-labelledby="pinned-title"
	class="mx-auto mt-auto mb-0 max-h-[80dvh] w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col starting:open:translate-y-full"
>
	<header class="flex items-center gap-3 border-b border-default px-4 py-3">
		<Pin class="h-5 w-5 shrink-0 text-accent-primary" aria-hidden="true" />
		<h2 id="pinned-title" class="flex-1 text-h3">Pinned messages ({pinned.length})</h2>
		<button
			type="button"
			onclick={close}
			aria-label="Close"
			class="rounded-full p-1 text-secondary hover:bg-subtle"
		>
			<Cross class="h-5 w-5" aria-hidden="true" />
		</button>
	</header>
	<ul class="flex flex-col overflow-y-auto pb-[env(safe-area-inset-bottom)]">
		{#each pinned as pin (pin.id)}
			<li class="flex items-start gap-2 border-b border-default last:border-b-0">
				<button
					type="button"
					onclick={() => jump(pin.id)}
					class="flex min-w-0 flex-1 flex-col gap-1 py-3 pl-4 text-left hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none"
				>
					<span class="text-body-sm text-secondary">
						<span class="font-bold text-primary">{pin.senderName}</span>
						{#if pin.ts}· {formatTime(pin.ts)}{/if}
					</span>
					<span class="break-words whitespace-pre-line">{pin.body}</span>
				</button>
				{#if onUnpin}
					<button
						type="button"
						onclick={() => onUnpin(pin.id)}
						class="mt-3 mr-4 shrink-0 rounded-full border border-default bg-surface px-3 text-label-sm hover:bg-subtle"
					>
						Unpin
					</button>
				{/if}
			</li>
		{/each}
	</ul>
</dialog>
