<script lang="ts">
	import { pictureUrl } from '../lib/eventRoom.svelte.ts';

	type Size = 'small' | 'large';
	const sizeClass: Record<Size, string> = {
		small: 'h-7 w-7 text-label-sm',
		large: 'h-26 w-26 font-display text-display'
	};
	const pixels: Record<Size, number> = { small: 56, large: 208 };

	/** Shows the picture when there is one, otherwise the name's first letter. */
	let { mxc, name, size = 'small' }: { mxc: string; name: string; size?: Size } = $props();

	let initial = $derived(name.trim().replace(/^@/, '').charAt(0).toUpperCase() || '?');

	// Loaded with the access token (see pictureUrl).
	let src = $state<string | null>(null);
	$effect(() => {
		src = null;
		if (!mxc) return;
		let current = true;
		pictureUrl(mxc, pixels[size], pixels[size])
			.then((url) => current && (src = url))
			.catch(() => {});
		return () => (current = false);
	});
</script>

<span
	class={'flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-accent-primary text-on-accent ' +
		sizeClass[size]}
	aria-hidden="true"
>
	{#if src}
		<img {src} alt="" class="h-full w-full object-cover" />
	{:else}
		{initial}
	{/if}
</span>
