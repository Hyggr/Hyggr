// "When are you free?": one chat message (m.room.message with msgtype
// "hyggr.availability") offering some days, or some days split into time
// slots. Everyone marks the ones they can make with a follow-up
// (hyggr.availability.answer), and the message shows a heat map of when
// people are free.
//
// Two kinds:
// - days: whole days, as calendar dates ("2026-12-05"), the same date for
//   everyone wherever they are.
// - times: each day split into one-hour slots, with its first slot as an
//   absolute time (ISO, UTC), so people in another timezone see the slots in
//   their own time.
//
// Who posted it and the organisers can change the days and times later with
// a follow-up (hyggr.availability.edit) holding the whole new content; the
// latest one counts. Its kind can't change.
//
// In here a slot is named "<day index>:<slot index>"; a whole day is slot 0.
// Answers name slots by when they are instead (a date, or a slot's start in
// ISO), so they keep meaning the same slots after an edit. Each answer lists
// all the slots someone can make, and their latest one counts. An empty list
// means none work for them, which is still an answer. An answer with
// `withdrawn: true` takes your answer back, as if you never answered; its
// empty list is what clients from before it see instead.

import type { RelatedEvent } from '../../lib/relations.ts';
import { formatClock, formatDay, pad, toDateField } from '../../lib/format.ts';
import { getClient } from '../../lib/matrix.svelte.ts';

export const AVAILABILITY_MSGTYPE = 'hyggr.availability';
/**
 * Content: { slots: the slot keys you can make }, or { slots: [], withdrawn: true }
 * to take your answer back. Replaces your earlier answer.
 */
export const ANSWER_TYPE = 'hyggr.availability.answer';
/** Content: the whole new Availability. Only counts from who posted it or an organiser. */
export const EDIT_TYPE = 'hyggr.availability.edit';

export const MAX_DAYS = 14;
/** How far apart the first and last day offered may be. */
const MAX_RANGE_DAYS = 31;
const MAX_SLOTS_PER_DAY = 24;
/** Times are always split into whole hours. */
export const SLOT_MINUTES = 60;
export const DEFAULT_TITLE = 'When are you free?';

export type Availability =
	| { kind: 'days'; title: string; dates: string[] }
	| { kind: 'times'; title: string; starts: string[]; slotsPerDay: number };

export const slotId = (day: number, slot: number) => `${day}:${slot}`;

/** A slot id back as [day, slot]. */
export const parseSlotId = (id: string) => id.split(':').map(Number) as [number, number];

export const dayCount = (av: Availability) =>
	av.kind === 'days' ? av.dates.length : av.starts.length;

/** Slots per day: 1 for whole days. */
export const slotsPerDay = (av: Availability) => (av.kind === 'days' ? 1 : av.slotsPerDay);

function allSlots(av: Availability): string[] {
	const out: string[] = [];
	for (let d = 0; d < dayCount(av); d++)
		for (let s = 0; s < slotsPerDay(av); s++) out.push(slotId(d, s));
	return out;
}

/** "2026-12-05" as midnight that day in your timezone. */
export function localDate(date: string): Date {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(y, m - 1, d);
}

/** When a slot starts: midnight for a whole day, in your timezone. */
export function slotStart(av: Availability, day: number, slot: number): Date {
	if (av.kind === 'days') return localDate(av.dates[day]);
	return new Date(new Date(av.starts[day]).getTime() + slot * SLOT_MINUTES * 60_000);
}

/** A slot by when it is, as answers name it: its date, or its start in ISO. */
function slotKey(av: Availability, day: number, slot: number): string {
	return av.kind === 'days' ? av.dates[day] : slotStart(av, day, slot).toISOString();
}

// Read back to catch dates that don't exist, e.g. "2026-02-31", which Date rolls over.
const isDate = (d: unknown): d is string =>
	typeof d === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(d) && toDateField(localDate(d)) === d;

const isTime = (t: unknown): t is string => typeof t === 'string' && !Number.isNaN(Date.parse(t));

/** A message's (or an edit's) content as an Availability, or null if it's malformed. */
export function toAvailability(content: Record<string, unknown> | undefined): Availability | null {
	if (!content) return null;
	const title =
		typeof content.title === 'string' && content.title.trim() ? content.title : DEFAULT_TITLE;
	if (content.kind === 'days') {
		const dates = content.dates;
		if (!Array.isArray(dates) || !dates.length || dates.length > MAX_DAYS) return null;
		if (!dates.every(isDate)) return null;
		return { kind: 'days', title, dates };
	}
	if (content.kind === 'times') {
		const { starts, slotsPerDay } = content;
		if (!Array.isArray(starts) || !starts.length || starts.length > MAX_DAYS) return null;
		if (!starts.every(isTime)) return null;
		if (
			typeof slotsPerDay !== 'number' ||
			!Number.isInteger(slotsPerDay) ||
			slotsPerDay < 1 ||
			slotsPerDay > MAX_SLOTS_PER_DAY
		)
			return null;
		return { kind: 'times', title, starts, slotsPerDay };
	}
	return null;
}

/** Every date from `from` to `to` ("2026-12-05"), or an error message. */
export function datesBetween(from: string, to: string): string[] | string {
	if (!isDate(from) || !isDate(to)) return 'Pick the first and the last day.';
	const first = localDate(from);
	const last = localDate(to);
	if (last < first) return 'The last day must be on or after the first.';
	const out: string[] = [];
	for (const d = new Date(first); d <= last; d.setDate(d.getDate() + 1)) {
		if (out.length === MAX_RANGE_DAYS)
			return `Pick days within ${MAX_RANGE_DAYS} days of each other.`;
		out.push(toDateField(d));
	}
	return out;
}

/** "19:00" as minutes after midnight, or null if it isn't a time. */
function parseClock(time: string): number | null {
	const [h, m] = time.split(':').map(Number);
	return Number.isInteger(h) && Number.isInteger(m) ? h * 60 + m : null;
}

/** The same day as `date` at that many minutes after midnight, in your timezone. */
function atClock(date: Date, minutes: number): Date {
	const d = new Date(date);
	d.setHours(0, minutes);
	return d;
}

/** "07:00" for 7, and "24:00" for midnight at the end of the day. */
export const hourClock = (hour: number) => `${pad(hour)}:00`;

/** The daily window the form suggests for times. */
export const DEFAULT_WINDOW = { fromTime: '17:00', toTime: '22:00' };

export interface FormInput {
	title: string;
	kind: 'days' | 'times';
	dates: string[];
	/** The daily window for times, in whole hours ("17:00" to "22:00", or up to "24:00"). */
	fromTime: string;
	toTime: string;
}

/**
 * What to post, from the dates picked and, for times, the daily window in
 * your timezone. Returns an error message instead when it doesn't make sense.
 */
export function buildAvailability(input: FormInput): Availability | string {
	const title = input.title.trim() || DEFAULT_TITLE;
	const dates = [...new Set(input.dates)].filter(isDate).sort();
	if (!dates.length) return 'Pick at least one day.';
	if (dates.length > MAX_DAYS) return `Pick at most ${MAX_DAYS} days.`;
	if (input.kind === 'days') return { kind: 'days', title, dates };

	const start = parseClock(input.fromTime);
	const end = parseClock(input.toTime);
	if (start === null || end === null) return 'Pick a start and an end time.';
	const minutes = end - start;
	if (minutes <= 0) return 'The end time must be after the start time.';
	if (minutes % SLOT_MINUTES) return 'Use whole hours between the times, e.g. 17:00 to 22:00.';
	const starts = dates.map((date) => atClock(localDate(date), start).toISOString());
	return { kind: 'times', title, starts, slotsPerDay: minutes / SLOT_MINUTES };
}

/** The form's fields for changing `av`: its dates and, for times, its daily window in your timezone. */
export function formInput(av: Availability): FormInput {
	const dates = Array.from({ length: dayCount(av) }, (_, d) => toDateField(slotStart(av, d, 0)));
	if (av.kind === 'days') {
		return { title: av.title, kind: 'days', dates, ...DEFAULT_WINDOW };
	}
	const hour = slotStart(av, 0, 0).getHours();
	return {
		title: av.title,
		kind: 'times',
		dates,
		fromTime: hourClock(hour),
		toTime: hourClock(Math.min(24, hour + av.slotsPerDay))
	};
}

/** "Fri 5 Dec" or "Fri 5 Dec, 18:00–20:00" for slots `from` up to (not including) `to`. */
export function formatSlots(av: Availability, day: number, from: number, to: number): string {
	const start = slotStart(av, day, from);
	if (av.kind === 'days') return formatDay(start);
	return `${formatDay(start)}, ${formatClock(start)}–${formatClock(slotStart(av, day, to))}`;
}

export interface Answer {
	userId: string;
	name: string;
	own: boolean;
	/** Slot ids ("<day>:<slot>") in the current days and times. */
	slots: Set<string>;
}

// Answers sent before edits existed name slots by index, in the days and
// times there were when they were sent.
const isIndexId = (id: string) => /^\d+:\d+$/.test(id);

/** Times are compared as instants, however the ISO text is written. */
const normalKey = (av: Availability, key: string) =>
	av.kind === 'days' ? key : String(Date.parse(key));

/**
 * The days and times as they are now, after any edits, and everyone's latest
 * answer to them. `related` must be oldest first; `mayEdit` says whose edits
 * count. Answers lose the slots that no longer exist.
 */
export function resolve(
	original: Availability,
	related: RelatedEvent[],
	mayEdit: (userId: string) => boolean
): { av: Availability; answers: Answer[] } {
	let av = original;
	const byUser = new Map<string, { ev: RelatedEvent; keys: string[] }>();
	for (const ev of related) {
		if (ev.type === EDIT_TYPE && mayEdit(ev.senderId)) {
			const edited = toAvailability(ev.content);
			if (edited?.kind === original.kind) av = edited;
		} else if (ev.type === ANSWER_TYPE && Array.isArray(ev.content.slots)) {
			const keys: string[] = [];
			for (const id of ev.content.slots) {
				if (typeof id !== 'string') continue;
				if (!isIndexId(id)) keys.push(id);
				else {
					const [d, s] = parseSlotId(id);
					if (d < dayCount(av) && s < slotsPerDay(av)) keys.push(slotKey(av, d, s));
				}
			}
			// Deleted and re-added, so the latest answer is last.
			byUser.delete(ev.senderId);
			if (ev.content.withdrawn !== true) byUser.set(ev.senderId, { ev, keys });
		}
	}

	const idOf = new Map(
		allSlots(av).map((id) => {
			const [d, s] = parseSlotId(id);
			return [normalKey(av, slotKey(av, d, s)), id];
		})
	);
	const answers = [...byUser.values()].map(({ ev, keys }) => ({
		userId: ev.senderId,
		name: ev.senderName,
		own: ev.own,
		slots: new Set(keys.map((k) => idOf.get(normalKey(av, k))).filter((id): id is string => !!id))
	}));
	return { av, answers };
}

/** Consecutive slots on one day. */
export interface Range {
	day: number;
	from: number;
	/** The slot after the last one. */
	to: number;
}

interface Summary {
	answered: number;
	/** Who can make each slot. */
	free: Map<string, Answer[]>;
}

export function summarize(av: Availability, all: Answer[]): Summary {
	const free = new Map<string, Answer[]>();
	for (const id of allSlots(av)) free.set(id, []);
	for (const a of all) for (const id of a.slots) free.get(id)?.push(a);
	return { answered: all.length, free };
}

/**
 * The slots around `id` on its day that the same people can make, e.g. the
 * whole evening when the same friends are free all of it. Just the slot when
 * nobody can make it.
 */
export function rangeAround(av: Availability, free: Map<string, Answer[]>, id: string): Range {
	const [day, slot] = parseSlotId(id);
	const people = free.get(id) ?? [];
	// Every slot's list is filled in the same order, so comparing in order is enough.
	const same = (s: number) => {
		const other = free.get(slotId(day, s)) ?? [];
		return other.length === people.length && other.every((p, i) => p === people[i]);
	};
	let from = slot;
	let to = slot + 1;
	if (people.length) {
		while (from > 0 && same(from - 1)) from--;
		while (to < slotsPerDay(av) && same(to)) to++;
	}
	return { day, from, to };
}

/**
 * The event date for a range: its start and end for times. For a whole day,
 * that day at `time` ("19:00"), with no end.
 */
export function rangeDate(
	av: Availability,
	range: Range,
	time: string
): { date: string; endDate: string | null } | null {
	if (av.kind === 'times') {
		return {
			date: slotStart(av, range.day, range.from).toISOString(),
			endDate: slotStart(av, range.day, range.to).toISOString()
		};
	}
	const minutes = parseClock(time);
	if (minutes === null) return null;
	return { date: atClock(slotStart(av, range.day, 0), minutes).toISOString(), endDate: null };
}

/** An answer's content, from slot ids in `av`. */
export function answerContent(av: Availability, slots: Iterable<string>) {
	const keys = [...slots].map((id) => {
		const [d, s] = parseSlotId(id);
		return slotKey(av, d, s);
	});
	return { slots: keys.sort() };
}

/** An answer's content that takes your answer back. */
export const withdrawnContent = () => ({ slots: [], withdrawn: true });

export async function postAvailability(roomId: string, av: Availability): Promise<void> {
	const days = dayCount(av);
	const first = formatDay(slotStart(av, 0, 0));
	const last = formatDay(slotStart(av, days - 1, 0));
	const span = days > 1 ? `${first} – ${last}` : first;
	const hours =
		av.kind === 'times'
			? `, ${formatClock(slotStart(av, 0, 0))}–${formatClock(slotStart(av, 0, av.slotsPerDay))}`
			: '';
	// The SDK only knows its own msgtypes, hence the casts.
	await getClient().sendEvent(
		roomId,
		'm.room.message' as never,
		{
			msgtype: AVAILABILITY_MSGTYPE,
			// What other clients, e.g. Element, show instead.
			body: `🗓️ ${av.title} (${span}${hours}). Mark when you're free in Hyggr.`,
			...av
		} as never
	);
}
