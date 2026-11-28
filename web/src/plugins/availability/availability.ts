// "When are you free?": one chat message (m.room.message with msgtype
// "hyggr.availability") offering some days, or some days split into time
// slots. Everyone marks the ones they can make with a follow-up
// (hyggr.availability.answer, see lib/relations.ts), and the message shows
// when the most people, ideally everyone, are free.
//
// Two kinds:
// - days: whole days, as calendar dates ("2026-12-05"), the same date for
//   everyone wherever they are.
// - times: each day's first slot as an absolute time (ISO, UTC), so people in
//   another timezone see the slots in their own time.
//
// A slot is named "<day index>:<slot index>"; a whole day is slot 0. Each
// answer lists all the slots someone can make, and their latest one counts.
// An empty list means none work for them, which is still an answer.

import type { RelatedEvent } from '../../lib/relations.ts';
import { getClient } from '../../lib/matrix.svelte.ts';

export const AVAILABILITY_MSGTYPE = 'hyggr.availability';
/** Content: { slots: the slot ids you can make }. Replaces your earlier answer. */
export const ANSWER_TYPE = 'hyggr.availability.answer';

export const MAX_DAYS = 14;
/** How far apart the first and last day offered may be. */
export const MAX_RANGE_DAYS = 31;
export const MAX_SLOTS_PER_DAY = 24;
const SLOT_LENGTHS = [30, 60];
export const DEFAULT_TITLE = 'When are you free?';

export type Availability =
	| { kind: 'days'; title: string; dates: string[] }
	| { kind: 'times'; title: string; starts: string[]; slotMinutes: number; slotsPerDay: number };

export const slotId = (day: number, slot: number) => `${day}:${slot}`;

export const dayCount = (av: Availability) =>
	av.kind === 'days' ? av.dates.length : av.starts.length;

/** Slots per day: 1 for whole days. */
export const slotsPerDay = (av: Availability) => (av.kind === 'days' ? 1 : av.slotsPerDay);

/** All slot ids, day by day. */
export function allSlots(av: Availability): string[] {
	const out: string[] = [];
	for (let d = 0; d < dayCount(av); d++)
		for (let s = 0; s < slotsPerDay(av); s++) out.push(slotId(d, s));
	return out;
}

/** "2026-12-05" as midnight that day in your timezone. */
function localDate(date: string): Date {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(y, m - 1, d);
}

/** When a slot starts: midnight for a whole day, in your timezone. */
export function slotStart(av: Availability, day: number, slot: number): Date {
	if (av.kind === 'days') return localDate(av.dates[day]);
	return new Date(new Date(av.starts[day]).getTime() + slot * av.slotMinutes * 60_000);
}

const isDate = (d: unknown): d is string =>
	typeof d === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(d) && !Number.isNaN(localDate(d).getTime());

const isTime = (t: unknown): t is string => typeof t === 'string' && !Number.isNaN(Date.parse(t));

/** A message's content as an Availability, or null if it's malformed. */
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
		const { starts, slotMinutes, slotsPerDay } = content;
		if (!Array.isArray(starts) || !starts.length || starts.length > MAX_DAYS) return null;
		if (!starts.every(isTime)) return null;
		if (typeof slotMinutes !== 'number' || !SLOT_LENGTHS.includes(slotMinutes)) return null;
		if (
			typeof slotsPerDay !== 'number' ||
			!Number.isInteger(slotsPerDay) ||
			slotsPerDay < 1 ||
			slotsPerDay > MAX_SLOTS_PER_DAY
		)
			return null;
		return { kind: 'times', title, starts, slotMinutes, slotsPerDay };
	}
	return null;
}

/** "2026-12-05" for a Date, in your timezone. */
export function toDateString(d: Date): string {
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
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
		out.push(toDateString(d));
	}
	return out;
}

/** The slot length for a window of this many minutes: half hours unless that's too many. */
export const slotLengthFor = (minutes: number) => (minutes <= 8 * 60 ? 30 : 60);

/**
 * What to post, from the dates picked and, for times, the daily window
 * ("17:00" to "22:00") in your timezone. Returns an error message instead
 * when it doesn't make sense.
 */
export function buildAvailability(input: {
	title: string;
	kind: 'days' | 'times';
	dates: string[];
	fromTime: string;
	toTime: string;
}): Availability | string {
	const title = input.title.trim() || DEFAULT_TITLE;
	const dates = [...new Set(input.dates)].filter(isDate).sort();
	if (!dates.length) return 'Pick at least one day.';
	if (dates.length > MAX_DAYS) return `Pick at most ${MAX_DAYS} days.`;
	if (input.kind === 'days') return { kind: 'days', title, dates };

	const [sh, sm] = input.fromTime.split(':').map(Number);
	const [eh, em] = input.toTime.split(':').map(Number);
	if ([sh, sm, eh, em].some((n) => !Number.isInteger(n))) return 'Pick a start and an end time.';
	const minutes = eh * 60 + em - (sh * 60 + sm);
	if (minutes <= 0) return 'The end time must be after the start time.';
	const slotMinutes = slotLengthFor(minutes);
	if (minutes % slotMinutes) {
		return slotMinutes === 30
			? 'Use times on the hour or half hour.'
			: 'For more than 8 hours, use whole hours between the times.';
	}
	const starts = dates.map((date) => {
		const d = localDate(date);
		d.setHours(sh, sm);
		return d.toISOString();
	});
	return { kind: 'times', title, starts, slotMinutes, slotsPerDay: minutes / slotMinutes };
}

const dayFormat = new Intl.DateTimeFormat(undefined, {
	weekday: 'short',
	day: 'numeric',
	month: 'short'
});
const timeFormat = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' });
export const formatDay = (d: Date) => dayFormat.format(d);
export const formatClock = (d: Date) => timeFormat.format(d);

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
	/** Your own answer, not on the server yet. */
	sending: boolean;
	slots: Set<string>;
}

/** Everyone's latest answer. `related` must be oldest first. Unknown slot ids are dropped. */
export function answers(av: Availability, related: RelatedEvent[]): Answer[] {
	const valid = new Set(allSlots(av));
	const byUser = new Map<string, Answer>();
	for (const ev of related) {
		if (ev.type !== ANSWER_TYPE || !Array.isArray(ev.content.slots)) continue;
		const slots = new Set(
			ev.content.slots.filter((id): id is string => typeof id === 'string' && valid.has(id))
		);
		// Deleted and re-added, so the latest answer is last.
		byUser.delete(ev.senderId);
		byUser.set(ev.senderId, {
			userId: ev.senderId,
			name: ev.senderName,
			own: ev.own,
			sending: ev.state === 'sending',
			slots
		});
	}
	return [...byUser.values()];
}

/** Consecutive slots on one day that the same people can make. */
export interface Range {
	day: number;
	from: number;
	/** The slot after the last one. */
	to: number;
	/** Who can make all of it. */
	people: Answer[];
}

export interface Summary {
	/** How many have answered. */
	answered: number;
	/** Who can make each slot. */
	free: Map<string, Answer[]>;
	/** How many can make the best slots; 0 when nobody can make any. */
	best: number;
	/** The best slots, joined into ranges where the same people can make them. */
	bestRanges: Range[];
}

export function summarize(av: Availability, all: Answer[]): Summary {
	const free = new Map<string, Answer[]>();
	for (const id of allSlots(av)) free.set(id, []);
	for (const a of all) for (const id of a.slots) free.get(id)?.push(a);
	const best = Math.max(0, ...[...free.values()].map((p) => p.length));

	const bestRanges: Range[] = [];
	if (best > 0) {
		for (let d = 0; d < dayCount(av); d++) {
			let current: Range | null = null;
			for (let s = 0; s < slotsPerDay(av); s++) {
				const people = free.get(slotId(d, s)) ?? [];
				const isBest = people.length === best;
				const same = current && isBest && samePeople(current.people, people);
				if (same && current) current.to = s + 1;
				else {
					current = isBest ? { day: d, from: s, to: s + 1, people } : null;
					if (current) bestRanges.push(current);
				}
			}
		}
	}
	return { answered: all.length, free, best, bestRanges };
}

const samePeople = (a: Answer[], b: Answer[]) =>
	a.length === b.length && a.every((p) => b.includes(p));

/**
 * The event date for a range: its start and end for times. For a whole day,
 * that day at `time` ("19:00"), with no end.
 */
export function rangeDate(
	av: Availability,
	range: Range,
	time = ''
): { date: string; endDate: string | null } | null {
	if (av.kind === 'times') {
		return {
			date: slotStart(av, range.day, range.from).toISOString(),
			endDate: slotStart(av, range.day, range.to).toISOString()
		};
	}
	const [h, m] = time.split(':').map(Number);
	if (!Number.isInteger(h) || !Number.isInteger(m)) return null;
	const d = slotStart(av, range.day, 0);
	d.setHours(h, m);
	return { date: d.toISOString(), endDate: null };
}

export const answerContent = (slots: Iterable<string>) => ({ slots: [...slots].sort() });

/** Posts the message in the chat. */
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
