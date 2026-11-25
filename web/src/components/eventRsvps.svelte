<script lang="ts">
	import {
		answer,
		createGuest,
		type Answer,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import Button from './button.svelte';
	import InputField from './inputField.svelte';
	import { RSVP_LABELS } from './RSVPBadge.svelte';
	import RsvpPicker from './rsvpPicker.svelte';

	/**
	 * Who's coming, the names on the participant list who haven't answered yet,
	 * and the buttons to give or change your own answer. Organisers can add
	 * names to the list.
	 */
	let {
		roomId,
		room,
		reportErrors
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors } = $props();

	// Names on the list that haven't answered: someone who has answered is
	// already in room.rsvps.
	const unanswered = $derived(
		room.guests.filter((g) => !room.rsvps.some((r) => r.userId === g.userId))
	);

	let busy = $state(false);
	async function choose(status: Answer) {
		if (!room.details || busy || room.myRsvp?.status === status) return;
		const version = room.details.version ?? 0;
		busy = true;
		await reportErrors(() => answer(roomId, status, version));
		busy = false;
	}

	let adding = $state(false);
	let newName = $state('');
	let saving = $state(false);
	async function add(e: SubmitEvent) {
		e.preventDefault();
		if (saving || !newName.trim()) return;
		saving = true;
		await reportErrors(async () => {
			await createGuest(room, roomId, newName);
			newName = '';
			adding = false;
		});
		saving = false;
	}
</script>

<div class="flex flex-col gap-3 rounded-md border border-default bg-subtle p-2">
	{#if room.rsvps.length || unanswered.length}
		<ul class="flex flex-col gap-1 px-2 pt-2 text-secondary">
			{#each room.rsvps as r (r.userId)}
				<li>
					{r.name}{r.userId === room.myRsvp?.userId ? ' (You)' : ''}
					is {RSVP_LABELS[r.status]}
					{#if r.outdated}<span class="text-body-sm italic">(before the plan changed)</span>{/if}
				</li>
			{/each}
			{#each unanswered as g (g.userId)}
				<li>{g.name} <span class="italic">hasn't answered yet</span></li>
			{/each}
		</ul>
	{:else}
		<p class="px-2 pt-2 text-secondary">Nobody has answered yet.</p>
	{/if}
	{#if room.canEdit}
		<div class="px-2">
			{#if adding}
				<form onsubmit={add} class="flex flex-col gap-2">
					<InputField
						label="Participant's name"
						bind:value={newName}
						maxlength={80}
						autocomplete="off"
						disabled={saving}
						autofocus
					/>
					<div class="flex flex-wrap items-center gap-3">
						<Button
							type="submit"
							name={saving ? 'Adding…' : 'Add'}
							disabled={saving || !newName.trim()}
						/>
						<Button
							variant="mutedLink"
							name="Cancel"
							disabled={saving}
							onClick={() => {
								adding = false;
								newName = '';
							}}
						/>
					</div>
				</form>
			{:else}
				<Button variant="link" name="+ Add participant" onClick={() => (adding = true)} />
			{/if}
		</div>
	{/if}
	<RsvpPicker selected={room.myRsvp?.status ?? null} onChoose={choose} disabled={busy} />
</div>
