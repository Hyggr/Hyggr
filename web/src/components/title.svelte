<script lang="ts">
	type Size = 'ExtraLarge' | 'Large' | 'Medium';

	const sizeClass: Record<Size, string> = {
		ExtraLarge: 'text-h1',
		Large: 'text-h2',
		Medium: 'text-h3'
	};

	let { title, size = 'Large' }: { title: string; size?: Size } = $props();
</script>

<h1 class={sizeClass[size]}>{title}</h1>
