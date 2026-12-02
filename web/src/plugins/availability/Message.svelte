<script lang="ts">
	import { untrack } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import Sheet from '../../components/sheet.svelte';
	import Tabs from '../../components/tabs.svelte';
	import Title from '../../components/title.svelte';
	import { toTimeField } from '../../lib/format.ts';
	import type { MessageProps } from '../types.ts';
	import Grid from './Grid.svelte';
	import {
		ANSWER_TYPE,
		answerContent,
		answers,
		formatSlots,
		pageCount,
		parseSlotId,
		rangeDate,
		slotStart,
		summarize,
		toAvailability,
		type Availability,
		type Range
	} from './availability.ts';

	/**
	 * "When are you free?" in the chat: when the most people can make it, and
	 * who hasn't answered. A tab switches to the heat map of everyone's answers,
	 * so the message stays short on a phone. You mark your own times in a sheet.
	 * An organiser can make a best time the event's date.
	 */
	let { message, event, setDetails, send }: MessageProps = $props();

	// The chat hands over a new copy of the content and the answers on every
	// sync. Comparing them as text keeps `av` and `all` the same until they
	// really change, so the summary and the grid aren't worked out again each time.
	const avText = $derived(JSON.stringify(toAvailability(message.custom?.content)));
	const av = $derived(JSON.parse(avText) as Availability | null);
	// An answer's content never changes; a new answer is a new event.
	const relatedKey = $derived(
		(message.custom?.related ?? []).map((e) => `${e.id}:${e.state}:${e.senderName}`).join()
	);
	const all = $derived.by(() => {
		void relatedKey;
		return av
			? answers(
					av,
					untrack(() => message.custom?.related ?? [])
				)
			: [];
	});
	const summary = $derived(av && summarize(av, all));
	const mine = $derived(all.find((a) => a.own));

	// The event's participants who haven't answered.
	const waiting = $derived(
		event.participants
			.filter((p) => !all.some((a) => a.userId === p.userId))
			.map((p) => (p.userId === event.myUserId ? 'you' : p.name))
	);

	const SHOWN_RANGES = 3;
	let allRanges = $state(false);
	let view = $state<string>('best');
	// The same message can be in the page more than once.
	const uid = $props.id();
	const SHOWN_WAITING = 4;
	const unit = $derived(av?.kind === 'days' ? 'day' : 'time');

	const footer = $derived.by(() => {
		const n = all.length;
		const answered = `${n} ${n === 1 ? 'has' : 'have'} answered`;
		if (!waiting.length) return answered;
		const shown = waiting.slice(0, SHOWN_WAITING);
		const more = waiting.length - shown.length;
		return `${answered} · Waiting for ${shown.join(', ')}${more ? ` and ${more} more` : ''}`;
	});

	const heading = $derived.by(() => {
		if (!summary) return '';
		if (summary.best < summary.answered)
			return `Most people (${summary.best} of ${summary.answered}) can make`;
		return summary.answered === 1 ? 'Best time so far' : `Everyone (${summary.answered}) can make`;
	});

	const names = (people: { name: string; own: boolean }[]) =>
		people.map((p) => (p.own ? 'You' : p.name)).join(', ');

	// Editing your answer, in a sheet: a copy of your slots, sent as one answer.
	// While saving, the sheet stays open, so a failed save keeps your draft.
	let sheet = $state<Sheet>();
	let draft = $state(new SvelteSet<string>());
	let saving = $state(false);
	// The week shown. Save is only on the last, so a later week isn't missed.
	let page = $state(0);
	const lastPage = $derived(!av || page >= pageCount(av) - 1);

	let sheetTop = $state<HTMLElement>();

	function edit() {
		draft = new SvelteSet(mine?.slots ?? []);
		page = 0;
		sheet?.open();
	}

	// Back to the top, where the week's dates are, so the change of week is seen.
	function nextPage() {
		page++;
		sheetTop?.scrollIntoView({ block: 'start' });
	}

	async function save() {
		if (!send || saving) return;
		saving = true;
		try {
			await send(ANSWER_TYPE, answerContent(draft));
			sheet?.close();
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
		const [d, s] = parseSlotId(focused);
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
		const d = new Date(event.details?.date ?? '');
		return Number.isNaN(d.getTime()) ? '' : toTimeField(d);
	}

	function startUsing(range: Range) {
		using = rangeKey(range);
		time = currentTime();
		useError = '';
	}

	async function useRange(e: SubmitEvent, range: Range) {
		e.preventDefault();
		if (!av || !setDetails || settingDate) return;
		const when = rangeDate(av, range, time);
		if (!when) {
			useError = 'Pick a time.';
			return;
		}
		settingDate = true;
		try {
			await setDetails(when);
			using = null;
		} catch {
			// Shown on the event page.
		} finally {
			settingDate = false;
		}
	}

	function isEventDate(range: Range): boolean {
		if (!av || !event.details?.date) return false;
		const set = new Date(event.details.date);
		const start = slotStart(av, range.day, range.from);
		if (av.kind === 'times') return set.getTime() === start.getTime();
		return set.toDateString() === start.toDateString();
	}
</script>

{#if !av || !summary}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else}
	{#snippet allTimes()}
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
			<span class="text-caption text-secondary">Tap a {unit} to see who can make it.</span>
		{/if}
	{/snippet}

	{#snippet bestTimes()}
		<div class="flex flex-col gap-2">
			<h3 class={'text-label ' + (summary.best === summary.answered ? 'text-going' : '')}>
				{heading}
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
							{:else if setDetails && using !== rangeKey(range)}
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
							<form
								onsubmit={(e) => useRange(e, range)}
								class="flex flex-col gap-2 rounded-md bg-subtle p-3"
							>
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
					name={allRanges ? 'Show fewer' : `Show ${summary.bestRanges.length - SHOWN_RANGES} more`}
					onClick={() => (allRanges = !allRanges)}
					class="self-start"
				/>
			{/if}
		</div>
	{/snippet}

	<section class="overflow-hidden rounded-md border border-default bg-surface">
		<div class="bg-accent-primary px-4 py-3 text-center text-on-accent">
			<Title title={av.title} />
		</div>

		<div class="flex flex-col gap-3 px-4 py-3">
			{#if summary.answered === 0}
				<p class="text-body-sm text-secondary">Nobody has answered yet.</p>
			{:else}
				<Tabs
					id="{uid}-view"
					label="What to show"
					tabs={[
						{ id: 'best', label: `Best ${unit}s` },
						{ id: 'all', label: `All ${unit}s` }
					]}
					bind:selected={view}
				/>
				<div
					id="{uid}-view-panel-{view}"
					role="tabpanel"
					aria-labelledby="{uid}-view-tab-{view}"
					class="flex flex-col gap-3"
				>
					{#if view === 'all'}
						{@render allTimes()}
					{:else if summary.best === 0}
						<p class="text-body-sm text-secondary">None of these work for anyone who answered.</p>
					{:else}
						{@render bestTimes()}
					{/if}
				</div>
			{/if}

			{#if send}
				<Button
					variant={mine ? 'secondary' : 'primary'}
					name={mine ? 'Change your answer' : "Mark when you're free"}
					onClick={edit}
				/>
			{/if}
		</div>

		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{footer}
		</p>
	</section>

	{#if send}
		<Sheet bind:this={sheet} title="Mark when you're free" subtitle={av.title} busy={saving}>
			<div bind:this={sheetTop} class="flex flex-col gap-3 p-4">
				<p class="text-body-sm text-secondary">
					{av.kind === 'days'
						? 'Tap the days you can make.'
						: 'Tap or drag over the times you can make.'}
				</p>
				<Grid {av} mode="edit" selected={draft} bind:page />
			</div>
			{#snippet footer()}
				<Button
					variant="secondary"
					name="Cancel"
					onClick={() => sheet?.close()}
					disabled={saving}
				/>
				<!-- One button, not two swapped by an if, so it keeps the keyboard focus. -->
				<Button
					name={lastPage ? (draft.size ? 'Save' : 'None work for me') : 'Next'}
					onClick={lastPage ? save : nextPage}
					disabled={saving}
				/>
			{/snippet}
		</Sheet>
	{/if}
{/if}
