<script lang="ts">
	let {
		name,
		onClick,
		ariaLabel,
		symbol
	}: {
		name: string;
		onClick: () => void;
		ariaLabel?: string;
		/** URL of an icon, e.g. from `import plus from '../../static/Vector.svg'` */
		symbol?: string;
	} = $props();
</script>

<button
	onclick={onClick}
	class="bg-accent flex items-center gap-2 rounded-xl bg-accent-primary p-2 text-on-accent"
	aria-label={ariaLabel}
>
	{name}
	{#if symbol}
		<img src={symbol} alt="" class="h-5 w-5" />
	{/if}
</button>
