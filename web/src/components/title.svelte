<script lang="ts">
	type Size = 'ExtraLarge' | 'Large' | 'Medium';

	const sizeClass: Record<Size, string> = {
		ExtraLarge: 'text-h1',
		Large: 'text-h2',
		Medium: 'text-h3'
	};

	let { title, size = 'Large' }: { title: string; size?: Size } = $props();
</script>

<!-- Wraps anywhere, so a long word (e.g. a link) can't widen the page. -->
<h1 class="{sizeClass[size]} max-w-full wrap-anywhere">{title}</h1>
