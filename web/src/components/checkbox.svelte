<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	let {
		label,
		checked = $bindable(false),
		hint,
		class: className = '',
		...rest
	}: {
		label: string;
		checked?: boolean;
		/** Small text under the label. */
		hint?: string;
		/** Classes for the whole field (box and text), e.g. a margin. */
		class?: string;
	} & Omit<HTMLInputAttributes, 'checked' | 'class' | 'type'> = $props();
</script>

<label class={'flex items-start gap-3 ' + className}>
	<input
		type="checkbox"
		bind:checked
		{...rest}
		class="mt-1 size-5 shrink-0 accent-accent-primary disabled:opacity-60"
	/>
	<span class="flex flex-col gap-1">
		<span class="text-label">{label}</span>
		{#if hint}
			<span class="text-body-sm text-secondary">{hint}</span>
		{/if}
	</span>
</label>
