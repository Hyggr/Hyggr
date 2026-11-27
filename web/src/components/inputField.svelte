<script lang="ts">
	import type { HTMLInputAttributes, HTMLTextareaAttributes } from 'svelte/elements';

	let {
		label,
		value = $bindable(''),
		hint,
		multiline = false,
		rows = 4,
		bold = false,
		hideLabel = false,
		borderless = false,
		class: className = '',
		...rest
	}: {
		label: string;
		value?: string;
		/** Small text under the field. */
		hint?: string;
		/** A text box for longer text instead of a single line. */
		multiline?: boolean;
		rows?: number;
		/** Bold label, as on the event page. */
		bold?: boolean;
		/** Only for screen readers, e.g. in a list of numbered options. */
		hideLabel?: boolean;
		/**
		 * Quiet: no outline or side padding, and small grey text. For the invite
		 * link, which is only there to copy.
		 */
		borderless?: boolean;
		/** Classes for the whole field (label and input), e.g. a width. */
		class?: string;
	} & Omit<HTMLInputAttributes, 'value' | 'class'> = $props();

	const inputClass = $derived(
		'w-full rounded-md bg-subtle py-2 placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary disabled:opacity-60' +
			// Without an outline, side padding would only look like a gap before the text.
			(borderless ? ' text-body-sm text-secondary' : ' border border-default px-3 text-body')
	);
</script>

<label class={'flex flex-col gap-2 ' + className}>
	<span class={hideLabel ? 'sr-only' : bold ? 'text-label' : 'text-body'}>{label}</span>
	{#if multiline}
		<!-- The same attributes (placeholder, maxlength, disabled, events) work on both. -->
		<textarea bind:value {rows} {...rest as HTMLTextareaAttributes} class={inputClass + ' resize-y'}
		></textarea>
	{:else}
		<input bind:value {...rest} class={inputClass} />
	{/if}
	{#if hint}
		<span class="text-body-sm text-secondary">{hint}</span>
	{/if}
</label>
