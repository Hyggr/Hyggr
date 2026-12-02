<script lang="ts">
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Location from '@iconify-svelte/akar-icons/location';
	import Pencil from '@iconify-svelte/akar-icons/pencil';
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
	import Title from './title.svelte';

	/**
	 * The event's page beside the chat: title, date, place, the description and
	 * who's coming (with your answer and the invite link). Those who can edit
	 * the event get a button for it.
	 */
	let {
		roomId,
		room,
		details,
		reportErrors
	}: {
		roomId: string;
		room: EventRoom;
		details: EventDetails;
		reportErrors: ReportErrors;
	} = $props();

	let editing = $state(false);
	let joining = $state(false);

	async function join() {
		joining = true;
		await reportErrors(() => joinEvent(roomId));
		joining = false;
	}
</script>

<section class="flex shrink-0 flex-col gap-2 rounded-md bg-surface p-3">
	<div class="flex items-center gap-2">
		<div class="min-w-0 wrap-break-word">
			<Title title={details.title} size="ExtraLarge" />
		</div>
		{#if room.canEdit}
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
			<span class="flex items-center gap-2 text-body-lg text-secondary">
				<Clock class="h-5 w-5 shrink-0 text-primary" />
				{formatDate(details.date)}
			</span>
			<span class="flex items-center gap-2 text-body-lg text-secondary">
				<Location class="h-5 w-5 shrink-0 text-primary" />
				{details.location || 'Place not decided yet'}
			</span>
		</div>
	</div>

	{#if details.description}
		<p class="pt-2 whitespace-pre-line">{details.description}</p>
	{/if}
	{#if room.membership === 'invite'}
		<div class="mt-2 flex justify-center">
			<Button name="Join event" onClick={join} disabled={joining} />
		</div>
	{:else}
		<div class="mt-2">
			<EventRsvps {roomId} {room} {reportErrors} />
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
