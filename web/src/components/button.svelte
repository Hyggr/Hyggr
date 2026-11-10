<script lang="ts">
	let {
		name,
		onClick,
		ariaLabel,
		symbol,
		disabled = false
	}: {
		name: string;
		onClick: () => void;
		ariaLabel?: string;
		/** URL of an icon, e.g. from `import plus from '../../static/Vector.svg'` */
		symbol?: string;
		disabled?: boolean;
	} = $props();
</script>

<button
	onclick={onClick}
	{disabled}
	class="bg-accent flex items-center gap-2 rounded-xl bg-accent-primary p-2 text-on-accent transition-opacity disabled:cursor-not-allowed disabled:opacity-60"
	aria-label={ariaLabel}
>
	{name}
	{#if symbol}
		<img src={symbol} alt="" class="h-5 w-5" />
	{/if}
</button>
