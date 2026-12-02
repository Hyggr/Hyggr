<script lang="ts">
	import type { HTMLSelectAttributes } from 'svelte/elements';

	/** A labelled dropdown, styled like InputField. */
	let {
		label,
		value = $bindable(''),
		options,
		hint,
		class: className = '',
		...rest
	}: {
		label: string;
		value?: string;
		/** The choices, as value and label. */
		options: { value: string; label: string }[];
		/** Small text under the field. */
		hint?: string;
		/** Classes for the whole field (label and dropdown), e.g. a width. */
		class?: string;
	} & Omit<HTMLSelectAttributes, 'value' | 'class'> = $props();
</script>

<label class={'flex flex-col gap-2 ' + className}>
	<span class="text-label">{label}</span>
	<select
		bind:value
		{...rest}
		class="w-full rounded-md border border-default bg-subtle px-3 py-2 text-body focus:outline-2 focus:outline-accent-primary disabled:opacity-60"
	>
		{#each options as option (option.value)}
			<option value={option.value}>{option.label}</option>
		{/each}
	</select>
	{#if hint}
		<span class="text-body-sm text-secondary">{hint}</span>
	{/if}
</label>
