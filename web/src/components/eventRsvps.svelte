<script lang="ts">
	import {
		ANSWERS,
		answer,
		createGuest,
		participants,
		type Answer,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import Button from './button.svelte';
	import InputField from './inputField.svelte';
	import InviteLink from './inviteLink.svelte';
	import { RSVP_LABELS } from './RSVPBadge.svelte';
	import RsvpPicker from './rsvpPicker.svelte';

	/**
	 * Who's coming, the participants who haven't answered yet (the organiser and
	 * the names on the list), and the buttons to give or change your own answer.
	 * Organisers can add names to the list. The invite link is under the title.
	 */
	let {
		roomId,
		room,
		reportErrors
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors } = $props();

	// The participants who haven't answered: the organiser first, then the names
	// on the list. Someone who has answered is already in room.rsvps.
	const unanswered = $derived(
		participants(room).filter((p) => !room.rsvps.some((r) => r.userId === p.userId))
	);

	const counts = $derived(
		Object.fromEntries(
			ANSWERS.map((a) => [a, room.rsvps.filter((r) => r.status === a).length])
		) as Record<Answer, number>
	);

	// Each answer in its own colour, as on the buttons below.
	const ANSWER_COLORS: Record<Answer, string> = {
		going: 'text-going',
		maybe: 'text-maybe',
		'cant-go': 'text-cant-go'
	};

	/** " (organiser)", " (You)", both or nothing, after a participant's name. */
	function tags(userId: string): string {
		const organiser = userId === room.organizer?.userId ? ' (organiser)' : '';
		return organiser + (userId === room.myUserId ? ' (You)' : '');
	}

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
	<div class="flex flex-col items-start gap-1 px-2">
		<h2 class="text-h3">Guest list ({room.rsvps.length + unanswered.length})</h2>
		{#if room.canEdit}
			{#if adding}
				<form onsubmit={add} class="flex w-full flex-col gap-2">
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
		{/if}
		{#if room.inviteLink}
			<div class="w-full pt-1">
				<InviteLink link={room.inviteLink} {reportErrors} />
			</div>
		{/if}
	</div>
	{#if room.rsvps.length || unanswered.length}
		<ul class="flex flex-col gap-1 px-2 text-secondary">
			{#each room.rsvps as r (r.userId)}
				<li>
					{r.name}{tags(r.userId)}
					is <span class={ANSWER_COLORS[r.status]}>{RSVP_LABELS[r.status]}</span>
					{#if r.outdated}<span class="text-body-sm italic">(before the plan changed)</span>{/if}
				</li>
			{/each}
			{#each unanswered as g (g.userId)}
				<li>{g.name}{tags(g.userId)} <span class="italic">hasn't answered yet</span></li>
			{/each}
		</ul>
	{:else}
		<p class="px-2 text-secondary">Nobody has answered yet.</p>
	{/if}
	<RsvpPicker selected={room.myRsvp?.status ?? null} onChoose={choose} disabled={busy} {counts} />
</div>
