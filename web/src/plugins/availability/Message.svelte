<script lang="ts">
	import { untrack } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import Sheet from '../../components/sheet.svelte';
	import Title from '../../components/title.svelte';
	import { toTimeField } from '../../lib/format.ts';
	import type { MessageProps } from '../types.ts';
	import Form from './Form.svelte';
	import Grid from './Grid.svelte';
	import {
		ANSWER_TYPE,
		answerContent,
		EDIT_TYPE,
		formatSlots,
		formInput,
		parseSlotId,
		rangeAround,
		rangeDate,
		resolve,
		slotStart,
		summarize,
		toAvailability,
		withdrawnContent,
		type Answer,
		type Availability,
		type Range
	} from './availability.ts';

	/**
	 * "When are you free?" in the chat: a heat map of everyone's answers, and
	 * who hasn't answered. Tapping a time shows who can make it, and lets an
	 * organiser make it the event's date. Whole days are marked by tapping them
	 * here, like voting in a poll; times are marked in a sheet, where they can
	 * be dragged over. Who posted it and the organisers can change the days and times.
	 */
	let { message, event, setDetails, send }: MessageProps = $props();

	const original = $derived(toAvailability(message.custom?.content));

	/** Whose edits count: who posted it, and the organisers. */
	const mayEdit = (userId: string) =>
		userId === message.senderId || event.organizers.includes(userId);

	// The chat hands over a new copy of the content and the follow-ups on every
	// sync. Keying them as text keeps `av` and `all` the same until they really
	// change, so the summary and the grid aren't worked out again each time.
	// A follow-up's content never changes; a new one is a new event.
	const relatedKey = $derived(
		(message.custom?.related ?? []).map((e) => `${e.id}:${e.state}:${e.senderName}`).join() +
			'|' +
			event.organizers.join() +
			'|' +
			JSON.stringify(original)
	);
	const resolved = $derived.by(() => {
		void relatedKey;
		return untrack(() =>
			original ? resolve(original, message.custom?.related ?? [], mayEdit) : null
		);
	});
	// Parsed back from text, so `av` stays the same object until the days and times change.
	const avText = $derived(JSON.stringify(resolved?.av ?? null));
	const av = $derived(JSON.parse(avText) as Availability | null);
	const answers = $derived(resolved?.answers ?? []);
	const sentMine = $derived(answers.find((a) => a.own));

	// Your newest days tapped, or 'withdrawn' after taking your answer back,
	// until the chat has them: the echo of an earlier tap mustn't undo them, or
	// the next tap would build on the older answer.
	let tapped = $state.raw<Set<string> | 'withdrawn' | null>(null);
	$effect(() => {
		const got = sentMine?.slots;
		if (tapped === 'withdrawn' ? !sentMine : sameSlots(tapped, got)) tapped = null;
	});
	const sameSlots = (a: Set<string> | null, b: Set<string> | undefined) =>
		!!a && !!b && a.size === b.size && [...a].every((id) => b.has(id));
	// Slot ids mean other days once the days change.
	$effect(() => {
		void avText;
		tapped = null;
	});

	const all = $derived.by(() => {
		const slots = tapped;
		if (!slots) return answers;
		if (slots === 'withdrawn') return answers.filter((a) => !a.own);
		if (sentMine) return answers.map((a) => (a.own ? { ...a, slots } : a));
		const me: Answer = { userId: event.myUserId, name: 'You', own: true, slots };
		return [...answers, me];
	});
	const summary = $derived(av && summarize(av, all));
	const mine = $derived(all.find((a) => a.own));
	/** Whole days are answered by tapping them in the card. */
	const tapToAnswer = $derived(!!send && av?.kind === 'days');
	const canChange = $derived(!!send && mayEdit(event.myUserId));

	// The event's participants who haven't answered.
	const waiting = $derived(
		event.participants
			.filter((p) => !all.some((a) => a.userId === p.userId))
			.map((p) => (p.userId === event.myUserId ? 'you' : p.name))
	);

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

	const names = (people: { name: string; own: boolean }[]) =>
		people.map((p) => (p.own ? 'You' : p.name)).join(', ');

	// Editing your answer, in a sheet: a copy of your slots, sent as one answer.
	// While saving, the sheet stays open, so a failed save keeps your draft.
	let sheet = $state<Sheet>();
	let draft = $state(new SvelteSet<string>());
	// The days and times as the sheet opened, which the draft's slot ids are in,
	// so a change to them meanwhile doesn't move your marks.
	let draftAv = $state.raw<Availability | null>(null);
	let saving = $state(false);
	// Save is only on the last week, so a later one isn't missed.
	let page = $state(0);
	let lastPage = $state(true);
	const finish = $derived(draft.size ? 'Save' : 'None work for me');

	let sheetTop = $state<HTMLElement>();

	function edit() {
		draft = new SvelteSet(mine?.slots ?? []);
		draftAv = av;
		page = 0;
		sheet?.open();
	}

	// Back to the top, where the week's dates are, so the change of week is seen.
	function nextPage() {
		page++;
		sheetTop?.scrollIntoView({ block: 'start' });
	}

	async function save() {
		if (!send || !draftAv || saving) return;
		saving = true;
		try {
			await send(ANSWER_TYPE, answerContent(draftAv, draft));
			sheet?.close();
		} catch {
			// Shown on the event page.
		} finally {
			saving = false;
		}
	}

	/** Marks or clears a whole day in your answer. Clearing your last day takes the answer back. */
	function toggleDay(id: string) {
		if (!send || !av) return;
		const next = new Set(mine?.slots ?? []);
		if (!next.delete(id)) next.add(id);
		const sent = next.size ? next : 'withdrawn';
		tapped = sent;
		send(ANSWER_TYPE, next.size ? answerContent(av, next) : withdrawnContent()).catch(() => {
			// Shown on the event page.
			if (tapped === sent) tapped = null;
		});
	}

	/** Answers that none of the days work for you. */
	function noneWork() {
		if (!send || !av) return;
		const next = new Set<string>();
		tapped = next;
		send(ANSWER_TYPE, answerContent(av, next)).catch(() => {
			if (tapped === next) tapped = null;
		});
	}

	// Changing the days and times, in another sheet. The form is made again each time it opens.
	let changeSheet = $state<Sheet>();
	let changing = $state(false);
	let changeOpened = $state(0);

	function startChange() {
		changeOpened++;
		changeSheet?.open();
	}

	async function change(next: Availability) {
		if (!send) return;
		changing = true;
		try {
			await send(EDIT_TYPE, { ...next });
			changeSheet?.close();
		} catch {
			// Shown on the event page.
		} finally {
			changing = false;
		}
	}

	// The slot tapped in the heat map, to show who can make it.
	let focused = $state<string | null>(null);
	// A slot id means another time once the days and times change, so let go of it then.
	$effect(() => {
		void avText;
		focused = null;
	});
	const focusedInfo = $derived.by(() => {
		if (!av || !summary || !focused || !summary.free.has(focused)) return null;
		const [d, s] = parseSlotId(focused);
		const can = summary.free.get(focused) ?? [];
		return {
			when: formatSlots(av, d, s, s + 1),
			can,
			cant: all.filter((a) => !can.includes(a)),
			range: rangeAround(av, summary.free, focused)
		};
	});

	// Making the tapped time the event's date: for a whole day, also the time.
	// The slot whose form is open, so tapping another slot closes it.
	let usingSlot = $state<string | null>(null);
	const using = $derived(usingSlot !== null && usingSlot === focused);
	let time = $state('');
	let useError = $state('');
	let settingDate = $state(false);

	/** The event's current time of day ("19:00"), to suggest for a whole day. */
	function currentTime(): string {
		const d = new Date(event.details?.date ?? '');
		return Number.isNaN(d.getTime()) ? '' : toTimeField(d);
	}

	function startUsing() {
		usingSlot = focused;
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
			usingSlot = null;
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
	<section class="overflow-hidden rounded-md border border-default bg-surface">
		<div class="bg-accent-primary px-4 py-3 text-center text-on-accent">
			<Title title={av.title} />
		</div>

		<div class="flex flex-col gap-3 px-4 py-3">
			<Grid
				{av}
				mode="heat"
				free={summary.free}
				answered={summary.answered}
				bind:focused
				mine={mine?.slots}
				onToggle={tapToAnswer ? toggleDay : undefined}
			/>
			{#if focusedInfo}
				{@const range = focusedInfo.range}
				<div class="flex flex-col gap-1 rounded-md bg-subtle px-3 py-2 text-body-sm">
					<span class="text-label-sm">{focusedInfo.when}</span>
					<span><span class="text-going">Can:</span> {names(focusedInfo.can) || 'nobody'}</span>
					{#if focusedInfo.cant.length}
						<span><span class="text-cant-go">Can't:</span> {names(focusedInfo.cant)}</span>
					{/if}
					{#if isEventDate(range)}
						<span class="text-going">The event's date</span>
					{:else if setDetails && !using}
						<Button variant="link" name="Use this time" onClick={startUsing} class="self-start" />
					{/if}
					{#if using}
						<form
							onsubmit={(e) => useRange(e, range)}
							class="mt-1 flex flex-col gap-2 border-t border-default pt-2"
						>
							{#if av.kind === 'days'}
								<InputField
									label="What time does it start?"
									hint={time ? undefined : 'Pick a time to set the date.'}
									type="time"
									bind:value={time}
									oninput={() => (useError = '')}
									disabled={settingDate}
									required
									autofocus={!time}
								/>
							{:else}
								<span>
									Make {formatSlots(av, range.day, range.from, range.to)} the event's date and time?
								</span>
							{/if}
							<ErrorMessage message={useError} />
							<div class="flex justify-end gap-2">
								<Button
									variant="secondary"
									name="Cancel"
									onClick={() => (usingSlot = null)}
									disabled={settingDate}
								/>
								<Button
									type="submit"
									name="Set the date"
									disabled={settingDate || (av.kind === 'days' && !time)}
								/>
							</div>
						</form>
					{/if}
				</div>
			{:else}
				<span class="text-caption text-secondary">
					{#if tapToAnswer}
						{mine ? 'Tap a day to change your answer' : 'Tap the days you can make'}, and a count to
						see who can make it.
					{:else}
						{summary.answered
							? `Tap a ${unit} to see who can make it.`
							: 'Nobody has answered yet.'}
					{/if}
				</span>
			{/if}

			{#if tapToAnswer}
				{#if mine && !mine.slots.size}
					<span class="text-body-sm text-secondary">You said none of these days work for you.</span>
				{:else if !mine}
					<Button
						variant="mutedLink"
						name="None of these work for me"
						onClick={noneWork}
						class="self-center"
					/>
				{/if}
			{:else if send}
				<Button
					variant={mine ? 'secondary' : 'primary'}
					name={mine ? 'Change your answer' : "Mark when you're free"}
					onClick={edit}
				/>
			{/if}
			{#if canChange}
				<Button
					variant="link"
					name="Change the days and times"
					onClick={startChange}
					class="self-center"
				/>
			{/if}
		</div>

		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{footer}
		</p>
	</section>

	{#if send && !tapToAnswer}
		<Sheet bind:this={sheet} title="Mark when you're free" subtitle={av.title} busy={saving}>
			<div bind:this={sheetTop} class="flex flex-col gap-3 p-4">
				<p class="text-body-sm text-secondary">
					{av.kind === 'days'
						? 'Tap the days you can make.'
						: 'Tap or drag over the times you can make.'}
				</p>
				<Grid av={draftAv ?? av} mode="edit" selected={draft} bind:page bind:lastPage />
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
					name={lastPage ? finish : 'Next'}
					onClick={lastPage ? save : nextPage}
					disabled={saving}
				/>
			{/snippet}
		</Sheet>
	{/if}

	{#if canChange}
		<Sheet
			bind:this={changeSheet}
			title="Change the days and times"
			subtitle={av.title}
			busy={changing}
		>
			{#key changeOpened}
				<Form
					initial={formInput(av)}
					lockKind
					submitName="Save"
					busy={changing}
					onsubmit={change}
					oncancel={() => changeSheet?.close()}
				/>
			{/key}
		</Sheet>
	{/if}
{/if}
