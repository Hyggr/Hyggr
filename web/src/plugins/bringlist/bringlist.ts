// A bring-list is one chat message (m.room.message with msgtype
// "hyggr.bringlist") listing what the event needs, e.g. drinks and chips.
// People then claim items with follow-up events (hyggr.bringlist.claim, see
// lib/relations.ts), and take them back the same way.
//
// Who brings what is worked out from all the claims, oldest first, by two
// rules, so every phone shows the same: the first claim of a free item wins,
// and only the one bringing an item can take it back.

import type { RelatedEvent } from '../../lib/relations.ts';
import { getClient } from '../../lib/matrix.svelte.ts';

export const BRINGLIST_MSGTYPE = 'hyggr.bringlist';
/** Content: { item: index into the list's items, claimed: false to take it back }. */
export const CLAIM_TYPE = 'hyggr.bringlist.claim';

export const MAX_ITEMS = 20;
export const MAX_ITEM_LENGTH = 60;

export interface BringList {
	/** e.g. "What should we bring?". May be empty. */
	title: string;
	items: string[];
}

export interface Claim {
	userId: string;
	name: string;
	own: boolean;
	/** Your own claim, not on the server yet. */
	sending: boolean;
}

/** A bring-list message's content, or null if it's malformed. */
export function toBringList(content: Record<string, unknown> | undefined): BringList | null {
	const items: unknown[] = Array.isArray(content?.items) ? content.items : [];
	if (
		items.length < 1 ||
		items.length > MAX_ITEMS ||
		!items.every((i) => typeof i === 'string' && i.trim() && i.length <= MAX_ITEM_LENGTH)
	) {
		return null;
	}
	const title = typeof content?.title === 'string' ? content.title : '';
	return { title, items: items as string[] };
}

/** Who brings each item, by index, from the list's follow-ups (oldest first). */
export function claims(list: BringList, related: RelatedEvent[]): Map<number, Claim> {
	const byItem = new Map<number, Claim>();
	for (const ev of related) {
		if (ev.type !== CLAIM_TYPE) continue;
		const item = ev.content.item;
		if (typeof item !== 'number' || !Number.isInteger(item) || item < 0) continue;
		if (item >= list.items.length) continue;
		const current = byItem.get(item);
		if (ev.content.claimed === false) {
			if (current?.userId === ev.senderId) byItem.delete(item);
		} else if (!current) {
			byItem.set(item, {
				userId: ev.senderId,
				name: ev.senderName,
				own: ev.own,
				sending: ev.state === 'sending'
			});
		}
	}
	return byItem;
}

/** Posts a bring-list in the chat. */
export async function postBringList(roomId: string, title: string, items: string[]): Promise<void> {
	// The SDK only knows its own msgtypes, hence the casts.
	await getClient().sendEvent(
		roomId,
		'm.room.message' as never,
		{
			msgtype: BRINGLIST_MSGTYPE,
			// What other clients, e.g. Element, show instead.
			body: `🧺 ${title || 'Bring list'}: ${items.join(', ')}`,
			title,
			items
		} as never
	);
}
