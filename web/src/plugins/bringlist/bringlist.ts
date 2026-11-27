// A bring-list is one chat message (m.room.message with msgtype
// "hyggr.bringlist") listing what the event needs, e.g. drinks and chips.
// People then claim items with follow-up events (hyggr.bringlist.claim, see
// lib/relations.ts), take them back the same way, and add more items to the
// list (hyggr.bringlist.add).
//
// The list and who brings what are worked out from all the follow-ups, oldest
// first, by these rules, so every phone shows the same: an added item goes at
// the end (unless the list is full or already has it), the first claim of a
// free item wins, and only the one bringing an item can take it back.
//
// A claim names a posted item by its index and an added item by the add's
// event id, so it stays on the right item even if adds arrive in another
// order on another phone, or one is redacted.

import type { RelatedEvent } from '../../lib/relations.ts';
import { getClient } from '../../lib/matrix.svelte.ts';

export const BRINGLIST_MSGTYPE = 'hyggr.bringlist';
/**
 * Content: { item: index into the posted items } or { add: event id of an
 * added item }, and claimed: false to take it back.
 */
export const CLAIM_TYPE = 'hyggr.bringlist.claim';
/** Content: { item: the new item's text }. */
export const ADD_TYPE = 'hyggr.bringlist.add';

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

/** An item: a posted one by its index, an added one by the add's event id. */
export type ItemRef = number | string;

export interface Item {
	text: string;
	ref: ItemRef;
	/** Added by you, not on the server yet (so it can't be claimed yet). */
	sending: boolean;
}

/** The list once the follow-ups are applied. */
export interface BringListState {
	items: Item[];
	/** Who brings each item. */
	claims: Map<ItemRef, Claim>;
}

/** What a claim of this item sends, without `claimed`. */
export const claimContent = (ref: ItemRef) =>
	typeof ref === 'number' ? { item: ref } : { add: ref };

const isItem = (i: unknown): i is string =>
	typeof i === 'string' && !!i.trim() && i.length <= MAX_ITEM_LENGTH;

/** Same item, ignoring case and spaces at the ends. */
const sameItem = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

/** A bring-list message's content, or null if it's malformed. */
export function toBringList(content: Record<string, unknown> | undefined): BringList | null {
	const items: unknown[] = Array.isArray(content?.items) ? content.items : [];
	if (items.length < 1 || items.length > MAX_ITEMS || !items.every(isItem)) return null;
	const title = typeof content?.title === 'string' ? content.title : '';
	return { title, items: items as string[] };
}

/** Whether `item` can be added: not empty, not too long, and not on the list yet. */
export function canAdd(items: string[], item: string): boolean {
	return isItem(item.trim()) && items.length < MAX_ITEMS && !items.some((i) => sameItem(i, item));
}

/** The items and who brings each, from the list's follow-ups (oldest first). */
export function bringListState(list: BringList, related: RelatedEvent[]): BringListState {
	const items: Item[] = list.items.map((text, i) => ({ text, ref: i, sending: false }));
	const byItem = new Map<ItemRef, Claim>();
	for (const ev of related) {
		if (ev.type === ADD_TYPE) {
			const item = ev.content.item;
			const texts = items.map((i) => i.text);
			if (typeof item !== 'string' || !canAdd(texts, item)) continue;
			items.push({ text: item.trim(), ref: ev.id, sending: ev.state === 'sending' });
			continue;
		}
		if (ev.type !== CLAIM_TYPE) continue;
		const ref = claimedRef(ev.content);
		// Only items on the list by then, and not your add still on its way.
		if (ref === null || !items.some((i) => i.ref === ref && !i.sending)) continue;
		const current = byItem.get(ref);
		if (ev.content.claimed === false) {
			if (current?.userId === ev.senderId) byItem.delete(ref);
		} else if (!current) {
			byItem.set(ref, {
				userId: ev.senderId,
				name: ev.senderName,
				own: ev.own,
				sending: ev.state === 'sending'
			});
		}
	}
	return { items, claims: byItem };
}

/** The item a claim's content names, or null if it names none. */
function claimedRef(content: Record<string, unknown>): ItemRef | null {
	const { item, add } = content;
	if (typeof add === 'string' && add) return add;
	if (typeof item === 'number' && Number.isInteger(item) && item >= 0) return item;
	return null;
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
