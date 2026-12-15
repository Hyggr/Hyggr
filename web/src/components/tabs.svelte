<script lang="ts" module>
	export interface Tab {
		id: string;
		label: string;
		/**
		 * Shows a dot after the label when set, e.g. for unread messages. The
		 * text is what the dot means, for screen readers: "new messages".
		 */
		dot?: string;
	}
</script>

<script lang="ts">
	/**
	 * A row of tabs, one selected, as a segmented control (the "Auth tabs" in
	 * Figma). Arrow keys move between them. Give each panel the ID
	 * `${id}-panel-${tab.id}`, role="tabpanel" and aria-labelledby
	 * `${id}-tab-${tab.id}`.
	 */
	let {
		id,
		tabs,
		selected = $bindable(),
		label,
		look = 'segmented'
	}: {
		/**
		 * segmented: labelled tabs in a row. dots: a small dot per tab with its
		 * label next to it, like page dots under a swipeable view.
		 */
		look?: 'segmented' | 'dots';
		/** Prefix for the tabs' and panels' IDs; unique on the page. */
		id: string;
		tabs: Tab[];
		/** The selected tab's id. Bindable. */
		selected: string;
		/** What the tabs switch between, for screen readers, e.g. "Chat". */
		label: string;
	} = $props();

	let buttons = $state<HTMLButtonElement[]>([]);

	function onKeydown(e: KeyboardEvent, i: number) {
		const last = tabs.length - 1;
		const next =
			e.key === 'ArrowRight'
				? (i + 1) % tabs.length
				: e.key === 'ArrowLeft'
					? (i + last) % tabs.length
					: e.key === 'Home'
						? 0
						: e.key === 'End'
							? last
							: null;
		if (next === null) return;
		e.preventDefault();
		selected = tabs[next].id;
		buttons[next]?.focus();
	}
</script>

{#if look === 'dots'}
	<div role="tablist" aria-label={label} class="flex items-center justify-center gap-2">
		{#each tabs as tab, i (tab.id)}
			{@const active = tab.id === selected}
			<!-- The padding keeps a finger-sized tap area around the small dot and label. -->
			<button
				bind:this={buttons[i]}
				type="button"
				role="tab"
				id="{id}-tab-{tab.id}"
				aria-controls="{id}-panel-{tab.id}"
				aria-selected={active}
				tabindex={active ? 0 : -1}
				onclick={() => (selected = tab.id)}
				onkeydown={(e) => onKeydown(e, i)}
				class="group flex items-center gap-2 rounded-full px-3 py-2 focus-visible:outline-2 focus-visible:outline-accent-primary"
			>
				<!-- The current page is a wider bar; something new on another page shows in the glow colour. -->
				<span
					aria-hidden="true"
					class={'block h-2 rounded-full transition-all duration-200 ' +
						(active
							? 'w-5 bg-accent-primary'
							: tab.dot
								? 'w-2 bg-accent-glow'
								: 'w-2 bg-secondary/40 group-hover:bg-secondary')}
				></span>
				<span
					class={'text-label-sm whitespace-nowrap ' +
						(active ? 'text-primary' : 'text-secondary group-hover:text-primary')}>{tab.label}</span
				>
				{#if tab.dot}
					<span class="sr-only">({tab.dot})</span>
				{/if}
			</button>
		{/each}
	</div>
{:else}
	<div role="tablist" aria-label={label} class="flex gap-1 rounded-md bg-subtle p-1">
		{#each tabs as tab, i (tab.id)}
			{@const active = tab.id === selected}
			<button
				bind:this={buttons[i]}
				type="button"
				role="tab"
				id="{id}-tab-{tab.id}"
				aria-controls="{id}-panel-{tab.id}"
				aria-selected={active}
				tabindex={active ? 0 : -1}
				onclick={() => (selected = tab.id)}
				onkeydown={(e) => onKeydown(e, i)}
				class={'flex flex-1 items-center justify-center gap-2 rounded-md px-3 py-2 text-label-sm focus-visible:outline-2 focus-visible:outline-accent-primary ' +
					(active ? 'bg-surface text-primary shadow-sm' : 'text-secondary hover:text-primary')}
			>
				{tab.label}
				{#if tab.dot}
					<span class="h-2 w-2 shrink-0 rounded-full bg-accent-primary" aria-hidden="true"></span>
					<span class="sr-only">({tab.dot})</span>
				{/if}
			</button>
		{/each}
	</div>
{/if}
