<script lang="ts">
	let {
		text,
		border = false,
		symbol
	}: {
		text: string;
		border?: boolean;
		/** URL of an icon, e.g. from `import clock from '../../static/clock-1.svg'` */
		symbol?: string;
	} = $props();
</script>

<div
	class={'flex flex-row justify-items-center' +
		(border ? ' rounded-md border-2 border-default bg-surface' : '')}
>
	{#if symbol}
		<img src={symbol} alt="" class="h-7" />
	{/if}
	<span class="px-2 text-h3">{text}</span>
</div>
