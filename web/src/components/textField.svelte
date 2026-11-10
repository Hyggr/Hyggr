<script lang="ts">
	let {
		text,
		border = false,
		symbol
	}: { text: string; border?: boolean; symbol?: string } = $props();
</script>

<div
	class={'flex flex-row justify-items-center' +
		(border ? ' rounded-xl border-2 border-default bg-surface' : '')}
>
	{#if symbol}
		<img src={'../static/' + symbol} alt="" class="h-7" />
	{/if}
	<h1 class="pr-2 pl-2 text-xl">{text}</h1>
</div>
