<script lang="ts">
	import { EVENT_ICONS } from '../lib/eventIcons.ts';

	/** A grid of the predefined event icons to pick one from. Tapping the chosen one again unpicks it. */
	let {
		value = $bindable(null),
		disabled = false,
		label = 'Icon',
		hint = "Shown when there's no picture"
	}: {
		/** The chosen icon's key, or null for none. */
		value?: string | null;
		disabled?: boolean;
		label?: string;
		hint?: string;
	} = $props();

	const uid = $props.id();
</script>

<div role="group" aria-labelledby="{uid}-label" class="flex flex-col gap-2">
	<span id="{uid}-label" class="text-body">{label}</span>
	{#if hint}<span class="-mt-1 text-body-sm text-secondary">{hint}</span>{/if}
	<div class="flex flex-wrap gap-2">
		{#each Object.entries(EVENT_ICONS) as [key, { label: name, icon: Icon }] (key)}
			{@const chosen = value === key}
			<button
				type="button"
				aria-label={name}
				aria-pressed={chosen}
				{disabled}
				onclick={() => (value = chosen ? null : key)}
				class={[
					'flex h-11 w-11 items-center justify-center rounded-md border transition-colors disabled:opacity-60',
					chosen
						? 'border-accent-primary bg-accent-primary text-on-accent'
						: 'border-default bg-subtle text-accent-primary hover:bg-surface'
				]}
			>
				<Icon class="h-6 w-6" aria-hidden="true" />
			</button>
		{/each}
	</div>
</div>
