// Change messages: a chat message the organiser's app sends after changing the
// event's date or place, so everyone gets a push notification for it (Matrix's
// default push rules don't notify for state events). Hyggr shows it as a grey
// line; other Matrix apps show its body.

import { EventType, RelationType, type MatrixClient } from 'matrix-js-sdk';
import { formatDate } from './format.ts';

/** The msgtype of a change message. */
export const EVENT_CHANGE = 'hyggr.event_change';

/** What a change message announces: the new date and/or place, null if cleared. */
export interface EventChange {
	date?: string | null;
	location?: string | null;
}

/** Saving again this soon edits your last change message instead of sending one. */
const EDIT_WINDOW_MS = 5 * 60_000;

/** The change a message's content announces, or null if it isn't a valid one. */
export function parseChange(content: Record<string, unknown>): EventChange | null {
	const raw = content[EVENT_CHANGE];
	if (!raw || typeof raw !== 'object') return null;
	const change: EventChange = {};
	for (const key of ['date', 'location'] as const) {
		if (!(key in raw)) continue;
		const value = (raw as Record<string, unknown>)[key];
		if (value !== null && typeof value !== 'string') return null;
		change[key] = value;
	}
	return 'date' in change || 'location' in change ? change : null;
}

/** "changed the date to Fri, 21 June at 12:30 and the place to Café Europa", or "removed the place". */
export function describeChange(
	change: EventChange,
	format: (date: string) => string = formatDate
): string {
	const changed: string[] = [];
	const removed: string[] = [];
	if ('date' in change) {
		if (change.date) changed.push(`the date to ${format(change.date)}`);
		else removed.push('the date');
	}
	if ('location' in change) {
		if (change.location) changed.push(`the place to ${change.location}`);
		else removed.push('the place');
	}
	const parts = [];
	if (changed.length) parts.push(`changed ${changed.join(' and ')}`);
	if (removed.length) parts.push(`removed ${removed.join(' and ')}`);
	return parts.join(' and ');
}

/**
 * Announces a change in the chat. If your last change message is only a few
 * minutes old, it's edited to include this change instead: edits aren't
 * pushed, so fixing a mistake doesn't notify everyone twice.
 */
export async function announceChange(
	client: MatrixClient,
	roomId: string,
	change: EventChange
): Promise<void> {
	const previous = lastOwnChange(client, roomId);
	const merged = previous ? { ...previous.change, ...change } : change;
	const content = {
		msgtype: EVENT_CHANGE,
		body: capitalize(describeChange(merged, bodyDate)),
		[EVENT_CHANGE]: merged
	};
	// The SDK only knows its own msgtypes, hence the casts.
	await client.sendEvent(
		roomId,
		EventType.RoomMessage as never,
		(previous
			? {
					...content,
					body: `* ${content.body}`,
					'm.new_content': content,
					'm.relates_to': { rel_type: RelationType.Replace, event_id: previous.id }
				}
			: content) as never
	);
}

/**
 * Your change message in the room, if it was sent within the edit window and
 * nobody has announced a change since: editing it then would hide theirs.
 */
function lastOwnChange(
	client: MatrixClient,
	roomId: string
): { id: string; change: EventChange } | null {
	const me = client.getUserId();
	const events = client.getRoom(roomId)?.getLiveTimeline().getEvents() ?? [];
	for (let i = events.length - 1; i >= 0; i--) {
		const ev = events[i];
		if (Date.now() - ev.localTimestamp > EDIT_WINDOW_MS) break;
		if (ev.getType() !== EventType.RoomMessage) continue;
		if (ev.isRedacted() || ev.isRelation(RelationType.Replace)) continue;
		// getContent() includes any edit already made to it.
		const content = ev.getContent();
		if (content.msgtype !== EVENT_CHANGE) continue;
		if (ev.getSender() !== me) return null;
		const change = parseChange(content);
		const id = ev.getId();
		if (change && id) return { id, change };
	}
	return null;
}

/**
 * A date in the body other apps and push notifications show: in English, like
 * the rest of the body, and with the time zone, as readers may be in another.
 */
function bodyDate(date: string): string {
	const d = new Date(date);
	if (Number.isNaN(d.getTime())) return date;
	return d.toLocaleString('en-GB', {
		weekday: 'short',
		day: 'numeric',
		month: 'long',
		hour: '2-digit',
		minute: '2-digit',
		timeZoneName: 'short'
	});
}

const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
