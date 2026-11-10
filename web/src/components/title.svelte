<script lang="ts">
	type Size = 'ExtraLarge' | 'Large';

	const sizeClass: Record<Size, string> = {
		ExtraLarge: 'text-3xl',
		Large: 'text-2xl'
	};

	let { title, size = 'Large' }: { title: string; size?: Size } = $props();
</script>

<h1 class={'font-serif font-bold ' + sizeClass[size]}>{title}</h1>
