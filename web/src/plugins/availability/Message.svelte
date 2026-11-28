<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import Title from '../../components/title.svelte';
	import { updateDetails } from '../../lib/eventRoom.svelte.ts';
	import type { MessageProps } from '../types.ts';
	import Grid from './Grid.svelte';
	import {
		ANSWER_TYPE,
		answerContent,
		answers,
		formatSlots,
		rangeDate,
		summarize,
		toAvailability,
		type Range
	} from './availability.ts';

	/**
	 * "When are you free?" in the chat: when the most people can make it, a
	 * heat map of everyone's answers, and who hasn't answered. You mark your
	 * own times in place. An organiser can make a best time the event's date.
	 */
	let { roomId, message, room, reportErrors, send }: MessageProps = $props();

	const av = $derived(toAvailability(message.custom?.content));
	const all = $derived(av ? answers(av, message.custom?.related ?? []) : []);
	const summary = $derived(av && summarize(av, all));
	const mine = $derived(all.find((a) => a.own));

	// The event's participants who haven't answered: the organiser, the names
	// on the list, and anyone who has RSVP'd.
	const waiting = $derived.by(() => {
		const people = new Map<string, string>();
		for (const p of [
			...(room.organizer ? [room.organizer] : []),
			...room.guests,
			...room.rsvps.map((r) => ({ userId: r.userId, name: r.name }))
		])
			people.set(p.userId, p.name);
		for (const a of all) people.delete(a.userId);
		return [...people.entries()].map(([userId, name]) => ({
			userId,
			name: userId === room.myUserId ? 'you' : name
		}));
	});

	const SHOWN_RANGES = 3;
	let allRanges = $state(false);
	const SHOWN_WAITING = 4;

	const footer = $derived.by(() => {
		const n = all.length;
		const answered = `${n} ${n === 1 ? 'has' : 'have'} answered`;
		if (!waiting.length) return answered;
		const shown = waiting.slice(0, SHOWN_WAITING).map((p) => p.name);
		const more = waiting.length - shown.length;
		return `${answered} · Waiting for ${shown.join(', ')}${more ? ` and ${more} more` : ''}`;
	});

	const names = (people: { name: string; own: boolean }[]) =>
		people.map((p) => (p.own ? 'You' : p.name)).join(', ');

	// Editing your answer: a copy of your slots, sent as one answer.
	let editing = $state(false);
	let draft = $state(new SvelteSet<string>());
	let saving = $state(false);

	function edit() {
		draft = new SvelteSet(mine?.slots ?? []);
		editing = true;
	}

	async function save() {
		if (!send || saving) return;
		saving = true;
		try {
			await send(ANSWER_TYPE, answerContent(draft));
			editing = false;
		} catch {
			// Shown on the event page.
		} finally {
			saving = false;
		}
	}

	// The slot tapped in the heat map, to show who can make it.
	let focused = $state<string | null>(null);
	const focusedInfo = $derived.by(() => {
		if (!av || !summary || !focused) return null;
		const [d, s] = focused.split(':').map(Number);
		const can = summary.free.get(focused) ?? [];
		return {
			when: formatSlots(av, d, s, s + 1),
			can,
			cant: all.filter((a) => !can.includes(a))
		};
	});

	// Making a best time the event's date: which range, and for a whole day the time.
	let using = $state<string | null>(null);
	const rangeKey = (r: Range) => `${r.day}:${r.from}:${r.to}`;
	let time = $state('');
	let useError = $state('');
	let settingDate = $state(false);

	/** The event's current time of day ("19:00"), to suggest for a whole day. */
	function currentTime(): string {
		const d = room.details?.date ? new Date(room.details.date) : null;
		if (!d || Number.isNaN(d.getTime())) return '';
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	function startUsing(range: Range) {
		using = rangeKey(range);
		time = currentTime();
		useError = '';
	}

	async function useRange(e: SubmitEvent) {
		e.preventDefault();
		const range = summary?.bestRanges.find((r) => rangeKey(r) === using);
		if (!av || !range || settingDate) return;
		const when = rangeDate(av, range, time);
		if (!when) {
			useError = 'Pick a time.';
			return;
		}
		settingDate = true;
		await reportErrors(async () => {
			await updateDetails(roomId, when);
			using = null;
		});
		settingDate = false;
	}

	/** Whether the event's date is already this range's start. */
	function isEventDate(range: Range): boolean {
		if (!av || !room.details?.date) return false;
		const set = new Date(room.details.date);
		const start = rangeDate(av, range, '00:00');
		if (!start) return false;
		if (av.kind === 'times') return set.getTime() === new Date(start.date).getTime();
		return set.toDateString() === new Date(start.date).toDateString();
	}
</script>

{#if !av || !summary}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else}
	<section class="overflow-hidden rounded-md border border-default bg-surface">
		<div class="bg-accent-primary px-4 py-3 text-center text-on-accent">
			<Title title={av.title} />
		</div>

		<div class="flex flex-col gap-3 px-4 py-3">
			{#if editing}
				<p class="text-body-sm text-secondary">
					{av.kind === 'days'
						? 'Tap the days you can make.'
						: 'Tap or drag over the times you can make.'}
				</p>
				<Grid {av} mode="edit" selected={draft} />
				<div class="flex justify-end gap-2">
					<Button
						variant="secondary"
						name="Cancel"
						onClick={() => (editing = false)}
						disabled={saving}
					/>
					<Button
						name={draft.size ? 'Save' : 'None work for me'}
						onClick={save}
						disabled={saving}
					/>
				</div>
			{:else}
				{#if summary.answered === 0}
					<p class="text-body-sm text-secondary">Nobody has answered yet.</p>
				{:else if summary.best === 0}
					<p class="text-body-sm text-secondary">None of these work for anyone who answered.</p>
				{:else}
					<div class="flex flex-col gap-2">
						<h3 class={'text-label ' + (summary.best === summary.answered ? 'text-going' : '')}>
							{summary.best === summary.answered
								? summary.answered === 1
									? 'Best time so far'
									: `Everyone (${summary.answered}) can make`
								: `Most people (${summary.best} of ${summary.answered}) can make`}
						</h3>
						<ul class="flex flex-col divide-y divide-default">
							{#each summary.bestRanges.slice(0, allRanges ? undefined : SHOWN_RANGES) as range (rangeKey(range))}
								<li class="flex flex-col gap-1 py-2">
									<div class="flex items-center gap-2">
										<span class="min-w-0 flex-1 text-label-sm">
											{formatSlots(av, range.day, range.from, range.to)}
										</span>
										{#if isEventDate(range)}
											<span class="shrink-0 text-body-sm text-going">The event's date</span>
										{:else if room.canEdit && send && using !== rangeKey(range)}
											<Button
												variant="link"
												name="Use this time"
												onClick={() => startUsing(range)}
												class="shrink-0"
											/>
										{/if}
									</div>
									<span class="text-body-sm text-secondary">{names(range.people)}</span>
									{#if using === rangeKey(range)}
										<form onsubmit={useRange} class="flex flex-col gap-2 rounded-md bg-subtle p-3">
											{#if av.kind === 'days'}
												<InputField
													label="What time does it start?"
													type="time"
													bind:value={time}
													oninput={() => (useError = '')}
													disabled={settingDate}
												/>
											{:else}
												<span class="text-body-sm"> Make this the event's date and time? </span>
											{/if}
											<ErrorMessage message={useError} />
											<div class="flex justify-end gap-2">
												<Button
													variant="secondary"
													name="Cancel"
													onClick={() => (using = null)}
													disabled={settingDate}
												/>
												<Button type="submit" name="Set the date" disabled={settingDate} />
											</div>
										</form>
									{/if}
								</li>
							{/each}
						</ul>
						{#if summary.bestRanges.length > SHOWN_RANGES}
							<Button
								variant="link"
								name={allRanges
									? 'Show fewer'
									: `Show ${summary.bestRanges.length - SHOWN_RANGES} more`}
								onClick={() => (allRanges = !allRanges)}
								class="self-start"
							/>
						{/if}
					</div>
				{/if}

				{#if summary.answered > 0}
					<Grid {av} mode="heat" free={summary.free} answered={summary.answered} bind:focused />
					{#if focusedInfo}
						<div class="flex flex-col gap-1 rounded-md bg-subtle px-3 py-2 text-body-sm">
							<span class="text-label-sm">{focusedInfo.when}</span>
							<span><span class="text-going">Can:</span> {names(focusedInfo.can) || 'nobody'}</span>
							{#if focusedInfo.cant.length}
								<span><span class="text-cant-go">Can't:</span> {names(focusedInfo.cant)}</span>
							{/if}
						</div>
					{:else}
						<span class="text-caption text-secondary"
							>Tap a {av.kind === 'days' ? 'day' : 'time'} to see who can make it.</span
						>
					{/if}
				{/if}

				{#if send}
					<Button
						variant={mine ? 'secondary' : 'primary'}
						name={mine ? 'Change your answer' : "Mark when you're free"}
						onClick={edit}
					/>
				{/if}
			{/if}
		</div>

		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{footer}
		</p>
	</section>
{/if}
