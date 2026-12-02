<script lang="ts">
	import type { Snippet } from 'svelte';

	type Variant = 'primary' | 'secondary' | 'danger' | 'link' | 'mutedLink' | 'icon' | 'pill';

	// Each variant sets its own shape and padding, so `class` only needs to add
	// things like a width.
	const variantClass: Record<Variant, string> = {
		primary: 'rounded-md px-5 py-2 text-label bg-accent-primary text-on-accent',
		secondary: 'rounded-md px-5 py-2 text-label border border-default bg-surface text-primary',
		danger: 'rounded-md px-5 py-2 text-label bg-cant-go text-on-accent',
		/** Text that looks like a link, e.g. "Change photo". */
		link: 'text-label-sm text-accent-primary hover:opacity-80 enabled:active:opacity-60',
		/** A quieter link, e.g. "Remove" or "Cancel". */
		mutedLink: 'text-label-sm text-secondary',
		/** Just an icon, e.g. a back arrow. Give it an ariaLabel. */
		icon: 'shrink-0 rounded-md p-1 text-primary hover:bg-subtle',
		/** A rounded pill, e.g. the account button in the header. */
		pill: 'rounded-full border border-default bg-surface p-1 text-label hover:bg-subtle'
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
		pressed,
		class: className = ''
	}: {
		/** For one of a set of choices: whether it's the chosen one. */
		pressed?: boolean;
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
	aria-pressed={pressed}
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
