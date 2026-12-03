// Follow-up events to plugin messages, e.g. claiming an item on a bring-list.
// A follow-up is its own event type, named after the message's msgtype
// (hyggr.bringlist → hyggr.bringlist.claim), with an m.reference relation to
// the message. Other clients ignore such events, and the server can list all
// of them for a message, also ones older than the loaded chat.
//
// The core only collects them. Each plugin works out what they mean from the
// whole list, the same way on every phone, since anyone can send anything.

import {
	Direction,
	EventStatus,
	RelationType,
	type MatrixClient,
	type MatrixEvent,
	type Room,
	type TimelineEvents
} from 'matrix-js-sdk';
import { getClient } from './matrix.svelte.ts';

/** A follow-up to a plugin's message, as the plugin sees it. */
export interface RelatedEvent {
	id: string;
	/** e.g. "hyggr.bringlist.claim". */
	type: string;
	senderId: string;
	senderName: string;
	/** When it was sent, by the server's clock. */
	ts: number;
	/** When it was sent by this device's clock, as ChatMessage.localTs. */
	localTs: number;
	own: boolean;
	/** sending: your own, not on the server yet. Ones that failed to send are left out. */
	state: 'sent' | 'sending';
	content: Record<string, unknown>;
}

/** Whether `type` is a follow-up type of messages with this msgtype. */
export const isFollowUpType = (msgtype: string, type: string) => type.startsWith(msgtype + '.');

/** Pages fetched per message at most, so a flood of follow-ups can't hold up the chat. */
const MAX_PAGES = 20;

/**
 * Collects the follow-ups of plugin messages in a room: the ones fetched from
 * the server when a message first shows, and the ones arriving after (from
 * the SDK's relations of the live timeline, including your unsent ones).
 * onChange runs when a fetch finishes; live ones come with the room's own
 * updates.
 */
export function watchRelated(onChange: () => void) {
	/** Per message: its follow-ups from the server, oldest first. Null while fetching. */
	const fetched = new Map<string, MatrixEvent[] | null>();
	let closed = false;

	async function fetchAll(client: MatrixClient, roomId: string, parentId: string) {
		const mapper = client.getEventMapper();
		const events: MatrixEvent[] = [];
		let from: string | undefined;
		for (let page = 0; page < MAX_PAGES; page++) {
			// The event type is null, not left out: the SDK would put "undefined" in the URL.
			// Encrypted follow-ups only show their type once decrypted, so all types are fetched.
			const res = await client.fetchRelations(roomId, parentId, RelationType.Reference, null, {
				dir: Direction.Forward,
				limit: 100,
				...(from ? { from } : {})
			});
			events.push(...res.chunk.map(mapper));
			if (!res.next_batch) break;
			from = res.next_batch;
		}
		return events;
	}

	return {
		/**
		 * The follow-ups of a message with this msgtype, oldest first. Starts
		 * fetching the older ones the first time it's asked for a message.
		 */
		get(room: Room, parentId: string, msgtype: string, order: Map<string, number>): RelatedEvent[] {
			const client = getClient();
			if (!fetched.has(parentId)) {
				fetched.set(parentId, null);
				fetchAll(client, room.roomId, parentId)
					.then((events) => {
						if (closed) return;
						fetched.set(parentId, events);
						onChange();
					})
					.catch(() => {
						// Couldn't fetch them: show only the ones in the loaded chat. Not
						// retried on every update, which could flood the server.
						if (!closed) fetched.set(parentId, []);
					});
			}

			// Prefer the room's own copy of an event: it gets redactions and decryption.
			const byId = new Map<string, MatrixEvent>();
			const older = fetched.get(parentId) ?? [];
			for (const ev of older) {
				const id = ev.getId();
				if (id) byId.set(id, room.findEventById(id) ?? ev);
			}
			for (const ev of room.relations.getAllChildEventsForEvent(parentId)) {
				const id = ev.getId();
				if (id && !byId.has(id)) byId.set(id, ev);
			}

			// The server's order for fetched ones, then the chat's order for newer ones.
			const rank = new Map(older.map((ev, i) => [ev.getId(), i]));
			const position = (ev: MatrixEvent) =>
				rank.get(ev.getId()) ?? older.length + (order.get(ev.getId() ?? '') ?? order.size);

			const me = client.getUserId();
			return [...byId.values()]
				.filter(
					(ev) =>
						!ev.isRedacted() &&
						ev.status !== EventStatus.NOT_SENT &&
						ev.status !== EventStatus.CANCELLED &&
						ev.getRelation()?.rel_type === RelationType.Reference &&
						isFollowUpType(msgtype, ev.getType())
				)
				.sort((a, b) => position(a) - position(b))
				.map((ev) => {
					const senderId = ev.getSender() ?? '';
					return {
						id: ev.getId() ?? '',
						type: ev.getType(),
						senderId,
						senderName: room.getMember(senderId)?.name ?? senderId,
						ts: ev.getTs(),
						localTs: ev.localTimestamp,
						own: senderId === me,
						state: ev.status && ev.status !== EventStatus.SENT ? 'sending' : 'sent',
						content: ev.getContent()
					};
				});
		},

		close() {
			closed = true;
		}
	};
}

/**
 * Sends a follow-up to a plugin's message. Its type must start with the
 * message's msgtype and a dot, e.g. "hyggr.bringlist.claim".
 */
export async function sendRelated(
	roomId: string,
	parentId: string,
	msgtype: string,
	type: string,
	content: Record<string, unknown>
): Promise<void> {
	if (!isFollowUpType(msgtype, type)) {
		throw new Error(
			`A follow-up to a ${msgtype} message must be a ${msgtype}.* event, not ${type}`
		);
	}
	// Plugin event types aren't in the SDK's list, hence the casts.
	await getClient().sendEvent(
		roomId,
		type as keyof TimelineEvents,
		{
			...content,
			'm.relates_to': { rel_type: RelationType.Reference, event_id: parentId }
		} as never
	);
}
