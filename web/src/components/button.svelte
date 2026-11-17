<script lang="ts">
	let {
		name,
		onClick,
		ariaLabel,
		symbol,
		disabled = false,
		type = 'button'
	}: {
		name: string;
		/** Not needed for a form's submit button: the form's onsubmit handles it. */
		onClick?: () => void;
		ariaLabel?: string;
		/** URL of an icon, e.g. from `import plus from '../../static/Vector.svg'` */
		symbol?: string;
		disabled?: boolean;
		/** "submit" makes it the button that sends its form (also on Enter). */
		type?: 'button' | 'submit';
	} = $props();
</script>

<button
	{type}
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
