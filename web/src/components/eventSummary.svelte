<script lang="ts">
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Location from '@iconify-svelte/akar-icons/location';
	import Pencil from '@iconify-svelte/akar-icons/pencil';
	import type { Snippet } from 'svelte';
	import type { EventDetails } from '../lib/matrix.svelte.ts';
	import {
		deleteEvent,
		removePicture,
		setPicture,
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
	 * The event's page beside the chat: title and organiser, what's decided
	 * (date, place and the pinned messages), the description and who's coming
	 * (with your answer and the invite link). Those who can edit the event get
	 * a button for it.
	 */
	let {
		roomId,
		room,
		details,
		reportErrors,
		pins
	}: {
		roomId: string;
		room: EventRoom;
		details: EventDetails;
		reportErrors: ReportErrors;
		/** The pinned messages, under the date and place. */
		pins?: Snippet;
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
	<div class="flex items-center gap-3">
		<EventPicture
			mxc={room.picture}
			icon={details.icon}
			canChange={false}
			size="square"
			{reportErrors}
		/>
		<div class="flex min-w-0 flex-col gap-1 wrap-break-word">
			<Title title={details.title} size="ExtraLarge" />
			{#if room.organizer}
				<span class="text-body text-secondary"
					>Event by <span class="font-bold text-primary">{room.organizer.name}</span></span
				>
			{/if}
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
	<!-- The conclusions: the chat is for discussing, this is what came of it. -->
	<div class="mt-2 flex flex-col gap-2 rounded-md border border-default bg-subtle p-3">
		<h2 class="text-h3">Decided</h2>
		<span class="flex items-center gap-2 text-body-lg text-secondary">
			<Clock class="h-5 w-5 shrink-0 text-primary" />
			{formatDate(details.date)}
		</span>
		<span class="flex items-center gap-2 text-body-lg wrap-break-word text-secondary">
			<Location class="h-5 w-5 shrink-0 text-primary" />
			{details.location || 'Place not decided yet'}
		</span>
		{#if pins}
			<div class="mt-2 border-t border-default pt-3">
				{@render pins()}
			</div>
		{/if}
	</div>

	{#if details.description}
		<div class="mt-2 flex flex-col gap-1 rounded-md border border-default bg-subtle p-3">
			<h2 class="text-h3">Description</h2>
			<p class="text-body-lg wrap-break-word whitespace-pre-line">{details.description}</p>
		</div>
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
		onSave={async (changes, newPicture) => {
			if (Object.keys(changes).length) await updateDetails(roomId, changes);
			if (newPicture) await setPicture(roomId, newPicture);
			else if (newPicture === null) await removePicture(roomId);
		}}
		onClose={() => (editing = false)}
		onDelete={room.canDelete
			? async () => {
					await deleteEvent(roomId);
					// Replaced, so Back doesn't lead to the deleted event.
					navigate('/home', { replace: true });
				}
			: undefined}
		picture={room.picture}
		canChangePicture={room.canChangePicture}
	/>
{/if}
