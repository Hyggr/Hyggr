<script lang="ts">
	import type { Snippet } from 'svelte';

	type Variant = 'primary' | 'secondary' | 'danger' | 'link' | 'mutedLink' | 'icon' | 'pill';

	// Each variant sets its own shape and padding, so `class` only needs to add
	// things like a width.
	const variantClass: Record<Variant, string> = {
		primary: 'rounded-xl p-2 bg-accent-primary text-on-accent',
		secondary: 'rounded-xl p-2 border border-default bg-surface text-primary',
		danger: 'rounded-xl p-2 bg-cant-go text-on-accent',
		/** Text that looks like a link, e.g. "Change photo". */
		link: 'text-sm font-bold text-accent-primary',
		/** A quieter link, e.g. "Remove" or "Cancel". */
		mutedLink: 'text-sm font-bold text-secondary',
		/** Just an icon, e.g. a back arrow. Give it an ariaLabel. */
		icon: 'shrink-0 rounded-lg p-1 text-primary hover:bg-subtle',
		/** A rounded pill, e.g. the account button in the header. */
		pill: 'rounded-full border border-default bg-surface p-1 font-bold hover:bg-subtle'
	};

	let {
		name,
		children,
		onClick,
		ariaLabel,
		symbol,
		disabled = false,
		type = 'button',
		variant = 'primary',
		class: className = ''
	}: {
		/** The button's text. Not needed when it has children. */
		name?: string;
		/** Content instead of `name`, such as an icon or an avatar. */
		children?: Snippet;
		/** Not needed for a form's submit button: the form's onsubmit handles it. */
		onClick?: () => void;
		ariaLabel?: string;
		/** URL of an icon, e.g. from `import plus from '../../static/Vector.svg'` */
		symbol?: string;
		disabled?: boolean;
		/** "submit" makes it the button that sends its form (also on Enter). */
		type?: 'button' | 'submit';
		variant?: Variant;
		/** Extra classes, e.g. a width. */
		class?: string;
	} = $props();
</script>

<button
	{type}
	onclick={onClick}
	{disabled}
	class={'flex items-center justify-center gap-2 transition-opacity disabled:cursor-not-allowed disabled:opacity-60 ' +
		variantClass[variant] +
		' ' +
		className}
	aria-label={ariaLabel}
>
	{#if children}
		{@render children()}
	{:else}
		{name}
	{/if}
	{#if symbol}
		<img src={symbol} alt="" class="h-5 w-5" />
	{/if}
</button>
