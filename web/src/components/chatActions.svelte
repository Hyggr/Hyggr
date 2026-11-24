<script lang="ts" module>
	import type Plus from '@iconify-svelte/akar-icons/plus';

	/** Something that can be added to the chat, e.g. a poll. */
	export interface ChatAction {
		label: string;
		/** Any akar icon, e.g. `import StatisticUp from '@iconify-svelte/akar-icons/statistic-up'`. */
		icon: typeof Plus;
		/** Called after the menu closes, e.g. to open the poll sheet. */
		onSelect: () => void;
	}
</script>

<script lang="ts">
	import PlusIcon from '@iconify-svelte/akar-icons/plus';

	/** The + next to the message box, and the menu of what it can add, above it. */
	let { actions }: { actions: ChatAction[] } = $props();

	let open = $state(false);
	let root = $state<HTMLElement>();

	function select(action: ChatAction) {
		open = false;
		action.onSelect();
	}

	// A tap anywhere outside closes the menu.
	function onWindowPointer(e: PointerEvent) {
		if (open && root && !root.contains(e.target as Node)) open = false;
	}

	function onKeydown(e: KeyboardEvent) {
		if (open && e.key === 'Escape') open = false;
	}
</script>

<svelte:window onpointerdown={onWindowPointer} onkeydown={onKeydown} />

<div bind:this={root} class="relative shrink-0">
	<button
		type="button"
		onclick={() => (open = !open)}
		aria-label="Add to the chat"
		aria-haspopup="menu"
		aria-expanded={open}
		class={'flex h-8 w-8 items-center justify-center rounded-full bg-accent-primary text-on-accent transition-transform duration-200 ' +
			(open ? 'rotate-45' : '')}
	>
		<PlusIcon class="h-5 w-5" aria-hidden="true" />
	</button>
	{#if open}
		<div
			role="menu"
			aria-label="Add to the chat"
			class="absolute bottom-[calc(100%+8px)] left-0 z-10 flex min-w-48 flex-col rounded-md border border-default bg-surface p-1 shadow-lg"
		>
			{#each actions as action (action.label)}
				<button
					type="button"
					role="menuitem"
					onclick={() => select(action)}
					class="flex min-h-11 items-center gap-3 rounded-md px-3 text-left text-label hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none"
				>
					<action.icon class="h-5 w-5 shrink-0 text-accent-primary" aria-hidden="true" />
					{action.label}
				</button>
			{/each}
		</div>
	{/if}
</div>
