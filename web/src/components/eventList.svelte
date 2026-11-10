<script lang="ts">
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';
	import ChevronUp from '@iconify-svelte/akar-icons/chevron-up';
	import EventCard from './eventCard.svelte';
	import TextField from './textField.svelte';

	let { title }: { title: string } = $props();

	let closed = $state(false);

	let amount_of_events = 2;
</script>

<div class="flex w-full flex-row justify-between">
	<div class="flex flex-row">
		<!--TODO: Put counter in text field-->
		<h1 class="pr-2 text-2xl font-bold">{title}</h1>
		<TextField text={amount_of_events.toString()} border={true} />
	</div>
	<button
		class="bg-accent rounded-xl border border-none bg-none p-1"
		onclick={() => (closed = !closed)}
		aria-label="Show events"
	>
		{#if closed}
			<ChevronDown class="h-5 w-5" />
		{:else}
			<ChevronUp class="h-5 w-5" />
		{/if}
	</button>
</div>
<!--TODO: make events dynamic instead of static-->
<!-- TODO: make proper date types and not just string-->
<div class="w-full self-start">
	{#if !closed}
		<EventCard
			src="../static/rush_hour_2.jpg"
			title="Movie Niiight!"
			date="Fri, 6 November at 19:00"
			alt="If you have not seen Rush hour, you have not experienced life properly."
		/>
	{/if}
</div>
