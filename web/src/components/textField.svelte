<script lang="ts">
	import type Clock from '@iconify-svelte/akar-icons/clock';

	let {
		text,
		border = false,
		icon: Icon
	}: {
		text: string;
		border?: boolean;
		/** An icon before the text, drawn in the text's colour, e.g. akar-icons' clock. */
		icon?: typeof Clock;
	} = $props();
</script>

<div
	class={'flex flex-row justify-items-center' +
		(border ? ' rounded-md border-2 border-default bg-surface' : '')}
>
	{#if Icon}
		<Icon class="h-7 w-7 shrink-0" aria-hidden="true" />
	{/if}
	<span class="px-2 text-h3">{text}</span>
</div>
