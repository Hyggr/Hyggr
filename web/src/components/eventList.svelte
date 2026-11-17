<script lang="ts">
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';
	import ChevronUp from '@iconify-svelte/akar-icons/chevron-up';
	import type { EventSummary } from '../lib/matrix.svelte.ts';
	import EventCard from './eventCard.svelte';
	import TextField from './textField.svelte';

	let { title, events }: { title: string; events: EventSummary[] } = $props();

	let closed = $state(false);

	// "Fri, 6 November at 19:00". The date is whatever the organiser set, so it
	// might not be a date we can read.
	function formatDate(date: string | null): string {
		if (!date) return 'Date not decided yet';
		const d = new Date(date);
		if (Number.isNaN(d.getTime())) return date;
		return d.toLocaleString(undefined, {
			weekday: 'short',
			day: 'numeric',
			month: 'long',
			hour: '2-digit',
			minute: '2-digit'
		});
	}
</script>

<div class="flex w-full flex-row justify-between">
	<div class="flex flex-row">
		<h1 class="pr-2 text-2xl font-bold">{title}</h1>
		<TextField text={events.length.toString()} border={true} />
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
<div class="flex w-full flex-col gap-2 self-start">
	{#if !closed}
		{#each events as event (event.roomId)}
			<EventCard title={event.title} date={formatDate(event.date)} />
		{/each}
	{/if}
</div>
