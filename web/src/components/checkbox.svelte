<script lang="ts">
	import Check from '@iconify-svelte/akar-icons/check';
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

<label class={'group flex items-start gap-3 has-disabled:opacity-60 ' + className}>
	<span class="relative flex size-5 shrink-0">
		<!-- The real input, invisible over the box that draws it, so it can still be
		     clicked (and tested) itself. -->
		<input
			type="checkbox"
			bind:checked
			{...rest}
			class="peer absolute inset-0 m-0 cursor-pointer opacity-0 disabled:cursor-default"
		/>
		<span
			aria-hidden="true"
			class="pointer-events-none flex size-5 items-center justify-center rounded-sm border-2 border-default bg-surface text-on-accent transition-colors peer-checked:border-accent-primary peer-checked:bg-accent-primary peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent-primary group-hover:peer-enabled:border-accent-primary"
		>
			{#if checked}
				<Check class="size-3.5" />
			{/if}
		</span>
	</span>
	<span class="flex flex-col gap-1">
		<span class="text-label">{label}</span>
		{#if hint}
			<span class="text-body-sm text-secondary">{hint}</span>
		{/if}
	</span>
</label>
