<script lang="ts">
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Enlarge from '@iconify-svelte/akar-icons/enlarge';
	import Reduce from '@iconify-svelte/akar-icons/reduce';
	import Location from '@iconify-svelte/akar-icons/location';
	import Pencil from '@iconify-svelte/akar-icons/pencil';
	import type { Snippet } from 'svelte';
	import type { EventDetails } from '../lib/matrix.svelte.ts';
	import {
		deleteEvent,
		updateDetails,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { formatDate } from '../lib/format.ts';
	import { joinEvent } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import Button from './button.svelte';
	import EditEvent from './editEvent.svelte';
	import EventPicture from './eventPicture.svelte';
	import EventRsvps from './eventRsvps.svelte';
	import RSVPBadge from './RSVPBadge.svelte';
	import Title from './title.svelte';

	/**
	 * The top of the event page: title, date, place and your answer. Tap it to see
	 * who's coming (with the invite link) and the description.
	 * Those who can edit the event get a button for it there too.
	 */
	let {
		roomId,
		room,
		details,
		reportErrors,
		back
	}: {
		roomId: string;
		room: EventRoom;
		details: EventDetails;
		reportErrors: ReportErrors;
		/** The back button, shown above the title on the left. */
		back: Snippet;
	} = $props();

	let expanded = $state(false);
	let editing = $state(false);
	let joining = $state(false);

	const going = $derived(room.rsvps.filter((r) => r.status === 'going').length);

	async function join() {
		joining = true;
		await reportErrors(() => joinEvent(roomId));
		joining = false;
	}
</script>

<!-- Expanded, it keeps its full height and pushes the chat down: the page scrolls. -->
<section class="flex shrink-0 flex-col gap-2 rounded-md bg-surface p-3">
	<div class="-mb-2 flex items-center justify-between">
		{@render back()}
		<Button
			variant="icon"
			onClick={() => (expanded = !expanded)}
			ariaLabel={expanded ? 'Show less' : 'Show more'}
		>
			{#if expanded}
				<Reduce class="h-4 w-4" />
			{:else}
				<Enlarge class="h-4 w-4" />
			{/if}
		</Button>
	</div>
	<div class="flex items-center gap-2">
		<button
			onclick={() => (expanded = !expanded)}
			aria-expanded={expanded}
			class="min-w-0 text-left wrap-break-word"
		>
			<Title title={details.title} size="ExtraLarge" />
		</button>
		{#if expanded && room.canEdit}
			<Button
				variant="icon"
				onClick={() => (editing = true)}
				ariaLabel="Edit event"
				class="ml-auto"
			>
				<Pencil class="h-4 w-4" />
			</Button>
		{/if}
	</div>
	<div class="flex items-center gap-3">
		{#if room.picture}
			<EventPicture mxc={room.picture} canChange={false} size="square" {reportErrors} />
		{/if}
		<div class="flex min-w-0 flex-col gap-2">
			<button
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				tabindex="-1"
				class="flex flex-col gap-2 text-left"
			>
				<span class="flex items-center gap-2 text-body-lg text-secondary">
					<Clock class="h-5 w-5 shrink-0 text-primary" />
					{formatDate(details.date)}
				</span>
			</button>
			<span class="flex items-center gap-2 text-body-lg text-secondary">
				<Location class="h-5 w-5 shrink-0 text-primary" />
				{details.location || 'Place not decided yet'}
			</span>
		</div>
	</div>

	{#if room.membership === 'invite'}
		<div class="mt-2 flex justify-center">
			<Button name="Join event" onClick={join} disabled={joining} />
		</div>
	{:else if expanded}
		{#if details.description}
			<p class="pt-2 whitespace-pre-line">{details.description}</p>
		{/if}
		<div class="mt-2">
			<EventRsvps {roomId} {room} {reportErrors} />
		</div>
	{:else if room.membership === 'join' || going}
		<div class="flex items-center gap-2">
			{#if room.membership === 'join'}
				<button onclick={() => (expanded = true)} aria-label="Change your answer">
					{#if room.myRsvp}
						<RSVPBadge status={room.myRsvp.status} />
					{:else}
						<span class="rounded-full border border-default px-4 text-label-sm"> Answer </span>
					{/if}
				</button>
			{/if}
			{#if going}
				<p class="text-body-sm text-secondary">{going} going</p>
			{/if}
		</div>
	{/if}
</section>

{#if editing}
	<EditEvent
		{details}
		onSave={(changes) => updateDetails(roomId, changes)}
		onClose={() => (editing = false)}
		onDelete={room.canDelete
			? async () => {
					await deleteEvent(roomId);
					// Replaced, so Back doesn't lead to the deleted event.
					navigate('/home', { replace: true });
				}
			: undefined}
		picture={room.canChangePicture ? picture : undefined}
	/>
	{#snippet picture()}
		<div class="flex justify-center">
			<EventPicture {roomId} mxc={room.picture} canChange size="small" {reportErrors} />
		</div>
	{/snippet}
{/if}
