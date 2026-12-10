<script lang="ts">
	type Size = 'ExtraLarge' | 'Large' | 'Medium';

	const sizeClass: Record<Size, string> = {
		ExtraLarge: 'text-h1',
		Large: 'text-h2',
		Medium: 'text-h3'
	};

	let { title, size = 'Large' }: { title: string; size?: Size } = $props();
</script>

<!-- Wraps anywhere: names set in other Matrix apps can be long words, like links. -->
<h1 class="{sizeClass[size]} max-w-full wrap-anywhere">{title}</h1>
