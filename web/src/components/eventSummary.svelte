<script lang="ts">
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Enlarge from '@iconify-svelte/akar-icons/enlarge';
	import Reduce from '@iconify-svelte/akar-icons/reduce';
	import Location from '@iconify-svelte/akar-icons/location';
	import Pencil from '@iconify-svelte/akar-icons/pencil';
	import type { Snippet } from 'svelte';
	import type { EventDetails } from '../lib/matrix.svelte.ts';
	import {
		setPlugins,
		updateDetails,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { instance, loadInstance } from '../lib/instance.svelte.ts';
	import { availablePlugins } from '../plugins/registry.ts';
	import { formatDate } from '../lib/format.ts';
	import { joinEvent } from '../lib/matrix.svelte.ts';
	import Button from './button.svelte';
	import EditEvent from './editEvent.svelte';
	import EventPicture from './eventPicture.svelte';
	import EventRsvps from './eventRsvps.svelte';
	import InviteLink from './inviteLink.svelte';
	import PluginToggles from './pluginToggles.svelte';
	import RSVPBadge from './RSVPBadge.svelte';
	import Title from './title.svelte';
	import YourName from './yourName.svelte';

	/**
	 * The top of the event page: title, date, place and your answer. Tap it to see
	 * the picture, who's coming, the description, your name and the invite link.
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

	// The plugins this instance offers, for the organisers' toggles.
	$effect(() => {
		loadInstance();
	});
	const offered = $derived(
		instance.disabledPlugins ? availablePlugins(instance.disabledPlugins) : []
	);
	let savingPlugins = $state(false);
	// The list just saved, shown until the change comes back through the sync.
	// Otherwise a second toggle in between would build on the old list and undo
	// the first. `before` is what the room said when it was saved: once the room
	// says something else, the sync has caught up.
	let pendingPlugins = $state<{ enabled: string[]; before: string } | null>(null);
	const shownPlugins = $derived(pendingPlugins?.enabled ?? room.plugins);
	$effect(() => {
		if (pendingPlugins && JSON.stringify(room.plugins) !== pendingPlugins.before)
			pendingPlugins = null;
	});
	async function choosePlugins(enabled: string[]) {
		const before = pendingPlugins?.before ?? JSON.stringify(room.plugins);
		pendingPlugins = { enabled, before };
		savingPlugins = true;
		await reportErrors(async () => {
			try {
				await setPlugins(roomId, enabled);
			} catch (err) {
				pendingPlugins = null;
				throw err;
			}
		});
		savingPlugins = false;
	}
	const going = $derived(room.rsvps.filter((r) => r.status === 'going').length);

	async function join() {
		joining = true;
		await reportErrors(() => joinEvent(roomId));
		joining = false;
	}
</script>

<section
	class={'flex flex-col gap-2 rounded-md bg-surface ' +
		// Expanded, it can be taller than the screen: it then scrolls, and the chat keeps its room.
		(expanded ? 'min-h-0 overflow-y-auto px-3 pb-3' : 'shrink-0 p-3')}
>
	{#if expanded}
		<div class="-mx-3 mb-1">
			<EventPicture {roomId} mxc={room.picture} canChange={false} {reportErrors} />
		</div>
	{/if}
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
	<div class="flex items-center justify-between gap-2">
		<span class="flex items-center gap-2 text-body-lg text-secondary">
			<Location class="h-5 w-5 shrink-0 text-primary" />
			{details.location || 'Place not decided yet'}
		</span>
		{#if room.membership === 'join' && !expanded}
			<button onclick={() => (expanded = true)} aria-label="Change your answer">
				{#if room.myRsvp}
					<RSVPBadge status={room.myRsvp.status} />
				{:else}
					<span class="rounded-full border border-default px-4 text-label-sm"> Answer </span>
				{/if}
			</button>
		{/if}
	</div>

	{#if room.membership === 'invite'}
		<div class="mt-2 flex justify-center">
			<Button name="Join event" onClick={join} disabled={joining} />
		</div>
	{:else if expanded}
		<div class="mt-2">
			<EventRsvps {roomId} {room} {reportErrors} />
		</div>
		{#if details.description}
			<p class="px-4 pt-2 whitespace-pre-line">{details.description}</p>
		{/if}
		<div class="px-2 pt-2">
			<YourName myName={room.myName} {reportErrors} />
		</div>
		{#if room.inviteLink}
			<div class="px-2 pt-2">
				<InviteLink link={room.inviteLink} {reportErrors} />
			</div>
		{/if}
		{#if room.canChoosePlugins && offered.length}
			<div class="px-2 pt-2">
				<PluginToggles
					plugins={offered}
					enabled={shownPlugins}
					onChange={choosePlugins}
					disabled={savingPlugins}
				/>
			</div>
		{/if}
	{:else if going}
		<p class="text-body-sm text-secondary">{going} going</p>
	{/if}
</section>

{#if editing}
	<EditEvent
		{details}
		onSave={(changes) => updateDetails(roomId, changes)}
		onClose={() => (editing = false)}
		picture={room.canChangePicture ? picture : undefined}
	/>
	{#snippet picture()}
		<EventPicture {roomId} mxc={room.picture} canChange {reportErrors} />
	{/snippet}
{/if}
