<script lang="ts">
	import ChevronDown from '@iconify-svelte/akar-icons/chevron-down';
	import ChevronUp from '@iconify-svelte/akar-icons/chevron-up';
	import { eventPath, formatDate } from '../lib/format.ts';
	import type { EventSummary } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import EventCard from './eventCard.svelte';
	import TextField from './textField.svelte';

	let { title, events }: { title: string; events: EventSummary[] } = $props();

	let closed = $state(false);
</script>

<div class="flex w-full flex-row justify-between">
	<div class="flex flex-row">
		<h1 class="pr-2 text-h3">{title}</h1>
		<TextField text={events.length.toString()} border={true} />
	</div>
	<button
		class="rounded-md p-1 hover:bg-subtle"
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
			<a
				href={eventPath(event.roomId)}
				onclick={(e) => {
					e.preventDefault();
					navigate(eventPath(event.roomId));
				}}
				class="rounded-md"
			>
				<EventCard
					title={event.title}
					date={formatDate(event.date)}
					location={event.location}
					mxc={event.picture ?? undefined}
					icon={event.icon}
				/>
			</a>
		{/each}
	{/if}
</div>
