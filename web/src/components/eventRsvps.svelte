<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import {
		ANSWERS,
		answer,
		participants,
		removeParticipant,
		type Answer,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import type { Participant } from '../lib/api.ts';
	import Button from './button.svelte';
	import InviteLink from './inviteLink.svelte';
	import { RSVP_LABELS } from './RSVPBadge.svelte';
	import RsvpPicker from './rsvpPicker.svelte';

	/**
	 * Who's coming, grouped by their answer, then those who haven't answered
	 * yet, and the buttons to give or change your own answer. Organisers can
	 * remove participants. The invite link is under the title.
	 */
	let {
		roomId,
		room,
		reportErrors
	}: { roomId: string; room: EventRoom; reportErrors: ReportErrors } = $props();

	const uid = $props.id();

	// The participants who haven't answered: the organiser first, then the names
	// on the list. Someone who has answered is already in room.rsvps.
	const unanswered = $derived(
		participants(room).filter((p) => !room.rsvps.some((r) => r.userId === p.userId))
	);

	const byAnswer = $derived(
		Object.fromEntries(ANSWERS.map((a) => [a, room.rsvps.filter((r) => r.status === a)])) as Record<
			Answer,
			EventRoom['rsvps']
		>
	);

	const counts = $derived(
		Object.fromEntries(ANSWERS.map((a) => [a, byAnswer[a].length])) as Record<Answer, number>
	);

	const total = $derived(room.rsvps.length + unanswered.length);
	const limit = $derived(room.details?.maxParticipants);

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

	// An answer given before the plan changed isn't shown as chosen, so tapping
	// it gives it again for the new plan instead of taking it back.
	const current = $derived(room.myRsvp && !room.myRsvp.outdated ? room.myRsvp.status : null);

	let busy = $state(false);
	async function choose(status: Answer | null) {
		if (!room.details || busy || current === status) return;
		const version = room.details.version ?? 0;
		busy = true;
		await reportErrors(() => answer(roomId, status, version));
		busy = false;
	}

	const canRemove = (userId: string) =>
		room.canRemoveParticipants && userId !== room.myUserId && !room.organizers.includes(userId);

	let removing = $state<string | null>(null);
	async function remove(p: Participant) {
		if (removing || !window.confirm(`Remove ${p.name} from the event?`)) return;
		removing = p.userId;
		await reportErrors(() => removeParticipant(room, roomId, p.userId));
		removing = null;
	}
</script>

{#snippet person(p: Participant, outdated = false)}
	<li class="flex items-center gap-2">
		<span class="min-w-0 flex-1 wrap-break-word">
			{p.name}{tags(p.userId)}
			{#if outdated}<span class="text-body-sm italic">(before the plan changed)</span>{/if}
		</span>
		{#if canRemove(p.userId)}
			<Button
				variant="icon"
				ariaLabel="Remove {p.name}"
				onClick={() => remove(p)}
				disabled={!!removing}
			>
				<Cross class="h-4 w-4 text-secondary" aria-hidden="true" />
			</Button>
		{/if}
	</li>
{/snippet}

<div class="flex flex-col gap-3">
	<div class="flex flex-col items-start gap-1">
		<h2 class="text-h3">
			Guest list ({limit ? `${total} of ${limit}` : total})
		</h2>
		{#if room.inviteLink}
			<div class="w-full pt-1">
				<InviteLink link={room.inviteLink} {reportErrors} />
			</div>
		{/if}
	</div>
	{#if total}
		<div class="flex flex-col gap-3 text-secondary">
			{#each ANSWERS as a (a)}
				{#if byAnswer[a].length}
					<section aria-labelledby="{uid}-{a}" class="flex flex-col gap-1">
						<h3 id="{uid}-{a}" class={'text-label ' + ANSWER_COLORS[a]}>
							{RSVP_LABELS[a]} ({byAnswer[a].length})
						</h3>
						<ul class="flex flex-col gap-1">
							{#each byAnswer[a] as r (r.userId)}
								{@render person(r, r.outdated)}
							{/each}
						</ul>
					</section>
				{/if}
			{/each}
			{#if unanswered.length}
				<section aria-labelledby="{uid}-none" class="flex flex-col gap-1">
					<h3 id="{uid}-none" class="text-label">No answer yet ({unanswered.length})</h3>
					<ul class="flex flex-col gap-1">
						{#each unanswered as p (p.userId)}
							{@render person(p)}
						{/each}
					</ul>
				</section>
			{/if}
		</div>
	{:else}
		<p class="text-secondary">Nobody has answered yet.</p>
	{/if}
	<RsvpPicker selected={current} onChoose={choose} disabled={busy} {counts} />
</div>
