<script lang="ts">
	import Title from './title.svelte';

	let {
		title,
		alt,
		src,
		date
	}: { title: string; alt: string | undefined; src: string; date: string } = $props();
</script>

<div class="flex flex-row gap-4 rounded-2xl border border-default bg-surface p-4">
	<img
		{alt}
		{src}
		sizes="auto, (max-width: 30em) 100vw, (max-width: 50em) 50vw, calc(33vw - 100px)"
		width="100"
		height="100"
        class="rounded-2xl"
	/>
	<div class="flex flex-col justify-around">
		<Title {title} />
        <p>{date}</p>
	</div>
</div>
