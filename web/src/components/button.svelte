<script lang="ts">
	import type CirclePlus from '@iconify-svelte/akar-icons/circle-plus';
	import type { Snippet } from 'svelte';

	type Variant =
		'primary' | 'secondary' | 'danger' | 'link' | 'mutedLink' | 'dangerLink' | 'icon' | 'pill';

	// Each variant sets its own shape and padding, so `class` only needs to add
	// things like a width.
	const variantClass: Record<Variant, string> = {
		primary: 'rounded-md bg-accent-primary text-on-accent',
		secondary: 'rounded-md border border-default bg-surface text-primary',
		danger: 'rounded-md bg-cant-go text-on-accent',
		/** Text that looks like a link, e.g. "Change photo". */
		link: 'text-label-sm text-accent-primary hover:opacity-80 enabled:active:opacity-60',
		/** A quieter link, e.g. "Remove" or "Cancel". */
		mutedLink: 'text-label-sm text-secondary',
		/** A link for something destructive that shouldn't stand out, e.g. "Delete event". */
		dangerLink: 'text-label-sm text-cant-go hover:opacity-80',
		/** Just an icon, e.g. a back arrow. Give it an ariaLabel. */
		icon: 'shrink-0 rounded-md p-1 text-primary hover:bg-subtle',
		/** A rounded pill, e.g. the account button in the header. */
		pill: 'rounded-full border border-default bg-surface p-1 text-label hover:bg-subtle'
	};

	// Padding and text for the boxed variants (primary, secondary and danger).
	type Size = 'small' | 'normal' | 'large';
	const sizeClass: Record<Size, string> = {
		small: 'px-3 py-1 text-label-sm',
		normal: 'px-5 py-2 text-label',
		large: 'px-6 py-3 text-h3'
	};
	const boxed: Variant[] = ['primary', 'secondary', 'danger'];

	let {
		name,
		children,
		onClick,
		ariaLabel,
		icon: Icon,
		disabled = false,
		type = 'button',
		variant = 'primary',
		size = 'normal',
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
		/** An icon after the name, drawn in the button's text colour, e.g. akar-icons' circle-plus. */
		icon?: typeof CirclePlus;
		disabled?: boolean;
		/** "submit" makes it the button that sends its form (also on Enter). */
		type?: 'button' | 'submit';
		variant?: Variant;
		/** Only for primary, secondary and danger buttons. */
		size?: Size;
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
		(boxed.includes(variant) ? ' ' + sizeClass[size] : '') +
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
	{#if Icon}
		<Icon class="h-5 w-5 shrink-0" aria-hidden="true" />
	{/if}
</button>
