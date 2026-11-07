<script lang="ts">
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';
	let { title }: { title: string } = $props();
	let amount_of_events = 2;
</script>

<!--TODO: add events component-->

<div class="flex w-full flex-row justify-between self-start">
	<div class="flex flex-row">
		<!--TODO: Put counter in text field-->
		<h2 class="text-2xl font-bold">{title} {amount_of_events}</h2>
	</div>
	<!--TODO: Add functionality to show/hide events-->
	<button class="bg-accent rounded-xl border border-none bg-none p-1" aria-label="Show events">
		<ChevronDown class="h-5 w-5" />
	</button>
</div>
