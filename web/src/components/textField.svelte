<script lang="ts">
	let {
		text,
		border = false,
		symbol
	}: { text: string; border?: boolean; symbol?: string } = $props();
</script>

<div
	class={'flex flex-row justify-items-center' +
		(border ? ' rounded-md border-2 border-default bg-surface' : '')}
>
	{#if symbol}
		<img src={'../static/' + symbol} alt="" class="h-7" />
	{/if}
	<span class="px-2 text-h3">{text}</span>
</div>
