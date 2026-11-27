// A bring-list is one chat message (m.room.message with msgtype
// "hyggr.bringlist") listing what the event needs, e.g. drinks and chips.
// People then claim items with follow-up events (hyggr.bringlist.claim, see
// lib/relations.ts), take them back the same way, add more items to the list
// (hyggr.bringlist.add) and remove them (hyggr.bringlist.remove).
//
// The list and who brings what are worked out from all the follow-ups, oldest
// first, by these rules, so every phone shows the same: an added item goes at
// the end (unless the list is full or already has it), the first claim of a
// free item wins, and only the one bringing an item can take it back. Whoever
// posted the list can remove any item, and whoever added an item can remove
// it, but not while someone else is bringing it, and not the last item.
//
// A claim or removal names a posted item by its index and an added item by the add's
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
/** Content: { item: index } or { add: event id }, as for a claim. */
export const REMOVE_TYPE = 'hyggr.bringlist.remove';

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
	/** Who added it; null for a posted item. */
	addedBy: string | null;
}

/** The list once the follow-ups are applied. */
export interface BringListState {
	items: Item[];
	/** Who brings each item. */
	claims: Map<ItemRef, Claim>;
}

/** Which item a claim or removal is about, as its content says it. */
export const refContent = (ref: ItemRef) =>
	typeof ref === 'number' ? { item: ref } : { add: ref };

/**
 * Whether this user may remove the item from `items`: they posted the list or
 * added the item, nobody else is bringing it, and it isn't the last item.
 */
export function canRemove(
	items: Item[],
	item: Item,
	claim: Claim | undefined,
	userId: string,
	posterId: string
): boolean {
	if (items.length <= 1 || item.sending || (claim && claim.userId !== userId)) return false;
	return userId === posterId || item.addedBy === userId;
}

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

/**
 * The items and who brings each, from the list's follow-ups (oldest first).
 * posterId is who posted the list.
 */
export function bringListState(
	list: BringList,
	related: RelatedEvent[],
	posterId: string
): BringListState {
	let items: Item[] = list.items.map((text, i) => ({
		text,
		ref: i,
		sending: false,
		addedBy: null
	}));
	const byItem = new Map<ItemRef, Claim>();
	for (const ev of related) {
		if (ev.type === ADD_TYPE) {
			const item = ev.content.item;
			const texts = items.map((i) => i.text);
			if (typeof item !== 'string' || !canAdd(texts, item)) continue;
			items.push({
				text: item.trim(),
				ref: ev.id,
				sending: ev.state === 'sending',
				addedBy: ev.senderId
			});
			continue;
		}
		if (ev.type === REMOVE_TYPE) {
			const ref = refOf(ev.content);
			const item = items.find((i) => i.ref === ref);
			if (!item || !canRemove(items, item, byItem.get(item.ref), ev.senderId, posterId)) continue;
			items = items.filter((i) => i !== item);
			byItem.delete(item.ref);
			continue;
		}
		if (ev.type !== CLAIM_TYPE) continue;
		const ref = refOf(ev.content);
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

/** The item a claim's or removal's content names, or null if it names none. */
function refOf(content: Record<string, unknown>): ItemRef | null {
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
