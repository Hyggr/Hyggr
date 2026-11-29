<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import type { Snippet } from 'svelte';
	import Button from './button.svelte';

	/**
	 * A modal sheet that slides up from the bottom of the screen, e.g. to ask
	 * when people are free. Open and close it with open() and close(). Its
	 * content is only in the page while it's open, so it starts afresh each time.
	 * Escape, the close button and a tap on the dimmed backdrop close it too,
	 * but not while `busy`, so a failed save can still show its error.
	 */
	let {
		title,
		subtitle,
		busy = false,
		children,
		footer
	}: {
		title: string;
		/** A smaller line under the title. */
		subtitle?: string;
		/** While saving or sending: only close() closes it then. */
		busy?: boolean;
		/** The content, which scrolls when it doesn't fit. It sets its own padding. */
		children: Snippet;
		/** Stays at the bottom while the content scrolls, e.g. Cancel and Save. */
		footer?: Snippet;
	} = $props();

	let dialog = $state<HTMLDialogElement>();
	let isOpen = $state(false);
	const id = $props.id();

	export function open() {
		isOpen = true;
		dialog?.showModal();
	}

	export function close() {
		dialog?.close();
	}

	function dismiss() {
		if (!busy) close();
	}

	// A tap on the backdrop must start there too: a drag from inside the
	// sheet that ends outside it also clicks the dialog itself.
	let pressedBackdrop = false;
</script>

<dialog
	bind:this={dialog}
	onpointerdown={(e) => (pressedBackdrop = e.target === dialog)}
	onclick={(e) => e.target === dialog && pressedBackdrop && dismiss()}
	oncancel={(e) => busy && e.preventDefault()}
	onclose={() => (isOpen = false)}
	aria-labelledby="{id}-title"
	class="mx-auto mt-auto mb-0 max-h-[90dvh] w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col starting:open:translate-y-full"
>
	<header class="flex items-center gap-3 border-b border-default px-4 py-3">
		<div class="flex min-w-0 flex-1 flex-col">
			<h2 id="{id}-title" class="text-h3">{title}</h2>
			{#if subtitle}
				<span class="truncate text-body-sm text-secondary">{subtitle}</span>
			{/if}
		</div>
		<Button variant="icon" ariaLabel="Close" onClick={dismiss} disabled={busy}>
			<Cross class="h-5 w-5" aria-hidden="true" />
		</Button>
	</header>
	{#if isOpen}
		<div class="min-h-0 flex-1 overflow-y-auto">
			{@render children()}
		</div>
		{#if footer}
			<div
				class="flex justify-end gap-2 border-t border-default px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
			>
				{@render footer()}
			</div>
		{/if}
	{/if}
</dialog>
