<script lang="ts">
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';

	let amount_of_events = 2;
</script>

<div class="flex w-full flex-row justify-between self-start">
	<div class="flex flex-row">
		<!--TODO: Put counter in text field-->
		<h2 class="text-2xl font-bold">Your Events {amount_of_events}</h2>
	</div>
	<button class="bg-accent rounded-xl border border-none bg-none p-1" aria-label="Show events">
		<ChevronDown class="h-5 w-5" />
	</button>
</div>
