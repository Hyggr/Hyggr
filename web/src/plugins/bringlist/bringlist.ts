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
	/** Who added it; null for a posted item. */
	addedBy: string | null;
	/** Added by you. */
	own: boolean;
	/** Added by you, not on the server yet: its ref changes once it is, so it can't be claimed or removed yet. */
	sending: boolean;
	/** Who brings it, if anyone. */
	claim?: Claim;
	/** Whether you can claim it now. */
	canClaim: boolean;
	/** Whether you can remove it now. */
	canRemove: boolean;
}

/** The list once the follow-ups are applied, as the viewer sees it. */
export interface BringListState {
	title: string;
	items: Item[];
	/** How many items someone brings. */
	taken: number;
	/** No more items can be added. */
	full: boolean;
}

/** Who posted the list. */
export interface Poster {
	userId: string;
	/** You did. */
	own: boolean;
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

/** Whether `text` can be added: not empty, not too long, and not on the list yet. */
export function canAdd(items: { text: string }[], text: string): boolean {
	return (
		isItem(text.trim()) && items.length < MAX_ITEMS && !items.some((i) => sameItem(i.text, text))
	);
}

/**
 * Whether someone may remove an item: they posted the list or added the item,
 * nobody else is bringing it, and it isn't the last of `count` items.
 */
function mayRemove(
	count: number,
	item: Item,
	by: { poster: boolean; adder: boolean; claimer: boolean }
): boolean {
	if (count <= 1 || item.sending || (item.claim && !by.claimer)) return false;
	return by.poster || by.adder;
}

/** The items and who brings each, from the list's follow-ups (oldest first). */
export function bringListState(
	list: BringList,
	related: RelatedEvent[],
	poster: Poster
): BringListState {
	const fresh = { claim: undefined, canClaim: false, canRemove: false };
	let items: Item[] = list.items.map((text, i) => ({
		...fresh,
		text,
		ref: i,
		addedBy: null,
		own: false,
		sending: false
	}));
	for (const ev of related) {
		if (ev.type === ADD_TYPE) {
			const text = ev.content.item;
			if (typeof text !== 'string' || !canAdd(items, text)) continue;
			items.push({
				...fresh,
				text: text.trim(),
				ref: ev.id,
				addedBy: ev.senderId,
				own: ev.own,
				sending: ev.state === 'sending'
			});
			continue;
		}
		if (ev.type !== CLAIM_TYPE && ev.type !== REMOVE_TYPE) continue;
		// Only items on the list by then.
		const ref = refOf(ev.content);
		const item = items.find((i) => i.ref === ref);
		if (!item) continue;
		if (ev.type === REMOVE_TYPE) {
			const by = {
				poster: ev.senderId === poster.userId,
				adder: ev.senderId === item.addedBy,
				claimer: ev.senderId === item.claim?.userId
			};
			if (mayRemove(items.length, item, by)) items = items.filter((i) => i !== item);
		} else if (ev.content.claimed === false) {
			if (item.claim?.userId === ev.senderId) item.claim = undefined;
		} else if (!item.claim && !item.sending) {
			item.claim = {
				userId: ev.senderId,
				name: ev.senderName,
				own: ev.own,
				sending: ev.state === 'sending'
			};
		}
	}
	for (const item of items) {
		item.canClaim = !item.claim && !item.sending;
		const by = { poster: poster.own, adder: item.own, claimer: !!item.claim?.own };
		item.canRemove = mayRemove(items.length, item, by);
	}
	return {
		title: list.title,
		items,
		taken: items.filter((i) => i.claim).length,
		full: items.length >= MAX_ITEMS
	};
}

/** Which item a claim's or removal's content names, or null if it names none. */
function refOf(content: Record<string, unknown>): ItemRef | null {
	const { item, add } = content;
	if (typeof add === 'string' && add) return add;
	if (typeof item === 'number' && Number.isInteger(item) && item >= 0) return item;
	return null;
}

const refContent = (ref: ItemRef) => (typeof ref === 'number' ? { item: ref } : { add: ref });

/** The content of a claim of this item, or of taking it back. */
export const claimContent = (ref: ItemRef, claimed: boolean) => ({ ...refContent(ref), claimed });

/** The content of removing this item. */
export const removeContent = refContent;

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
