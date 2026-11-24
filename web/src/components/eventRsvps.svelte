<script lang="ts">
	import {
		answer,
		type Answer,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { RSVP_LABELS } from './RSVPBadge.svelte';
	import RsvpPicker from './rsvpPicker.svelte';

	/** Who's coming, and the buttons to give or change your own answer. */
	let {
		roomId,
		room,
		reportErrors
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors } = $props();

	let busy = $state(false);
	async function choose(status: Answer) {
		if (!room.details || busy || room.myRsvp?.status === status) return;
		const version = room.details.version ?? 0;
		busy = true;
		await reportErrors(() => answer(roomId, status, version));
		busy = false;
	}
</script>

<div class="flex flex-col gap-3 rounded-md border border-default bg-subtle p-2">
	{#if room.rsvps.length}
		<ul class="flex flex-col gap-1 px-2 pt-2 text-secondary">
			{#each room.rsvps as r (r.userId)}
				<li>
					{r.name}{r.userId === room.myRsvp?.userId ? ' (You)' : ''}
					is {RSVP_LABELS[r.status]}
					{#if r.outdated}<span class="text-body-sm italic">(before the plan changed)</span>{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p class="px-2 pt-2 text-secondary">Nobody has answered yet.</p>
	{/if}
	<RsvpPicker selected={room.myRsvp?.status ?? null} onChoose={choose} disabled={busy} />
</div>
