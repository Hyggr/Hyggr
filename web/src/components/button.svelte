<script lang="ts">
	type Variant = 'primary' | 'secondary' | 'danger';

	const variantClass: Record<Variant, string> = {
		primary: 'bg-accent-primary text-on-accent',
		secondary: 'border border-default bg-surface text-primary',
		danger: 'bg-cant-go text-on-accent'
	};

	let {
		name,
		onClick,
		ariaLabel,
		symbol,
		disabled = false,
		type = 'button',
		variant = 'primary',
		class: className = ''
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
		/** "secondary" for Cancel and the like, "danger" for things like signing out. */
		variant?: Variant;
		/** Extra classes, e.g. a width. */
		class?: string;
	} = $props();
</script>

<button
	{type}
	onclick={onClick}
	{disabled}
	class={'flex items-center justify-center gap-2 rounded-xl p-2 transition-opacity disabled:cursor-not-allowed disabled:opacity-60 ' +
		variantClass[variant] +
		' ' +
		className}
	aria-label={ariaLabel}
>
	{name}
	{#if symbol}
		<img src={symbol} alt="" class="h-5 w-5" />
	{/if}
</button>
