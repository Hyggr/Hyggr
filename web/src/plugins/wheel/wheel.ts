// A wheel is one chat message (m.room.message with msgtype "hyggr.wheel"):
// its question, options and first result, decided by the phone that posts it.
// Anyone can spin it again with a follow-up (hyggr.wheel.spin, see
// lib/relations.ts) holding the new result, until whoever posted it ends it
// (hyggr.wheel.end). Everyone sees the same spins, and replaying one only
// animates it again on your own phone.

import { randomSpin, type WheelSpin } from '../../components/spinWheel.svelte';
import { getClient } from '../../lib/matrix.svelte.ts';
import type { RelatedEvent } from '../../lib/relations.ts';

export const WHEEL_MSGTYPE = 'hyggr.wheel';
/** Content: { spin: a WheelSpin over the wheel's options }. */
export const SPIN_TYPE = 'hyggr.wheel.spin';
/** Content: {}. Only counts from whoever posted the wheel. */
export const END_TYPE = 'hyggr.wheel.end';

export const MIN_OPTIONS = 2;
/** The wheel shows no more than this. */
export const MAX_OPTIONS = 10;

export interface Wheel {
	/** What it decides, e.g. "Where do we eat?". May be empty. */
	question: string;
	options: string[];
	spin: WheelSpin;
}

/** A wheel message's content, or null if it's malformed. */
export function toWheel(content: Record<string, unknown> | undefined): Wheel | null {
	// Rejected rather than trimmed: dropping an option would shift spin.index
	// onto another one than the fallback body names.
	const options: unknown[] = Array.isArray(content?.options) ? content.options : [];
	if (
		!options.every((o): o is string => typeof o === 'string') ||
		options.length < MIN_OPTIONS ||
		options.length > MAX_OPTIONS
	) {
		return null;
	}
	const spin = toSpin(content?.spin, options.length);
	if (!spin) return null;
	const question = typeof content?.question === 'string' ? content.question : '';
	return { question, options: options as string[], spin };
}

/** A spin over `count` options, or null if it's malformed. */
function toSpin(value: unknown, count: number): WheelSpin | null {
	const s = value as Partial<WheelSpin> | undefined;
	if (
		!s ||
		!Number.isInteger(s.index) ||
		s.index! < 0 ||
		s.index! >= count ||
		!Number.isInteger(s.jitter) ||
		!Number.isInteger(s.turns)
	) {
		return null;
	}
	return { index: s.index!, jitter: s.jitter!, turns: s.turns! };
}

/** A wheel once its follow-ups are applied. */
export interface WheelState {
	/** Every spin, the posted one first. */
	spins: WheelSpin[];
	/** The follow-up with the newest spin, or undefined while there's only the posted one. */
	last?: RelatedEvent;
	/** Whoever posted it has ended it: no more spins count. */
	ended: boolean;
}

/**
 * Applies a wheel's follow-ups, oldest first, the same way on every phone:
 * spins count until whoever posted it (posterId) ends it.
 */
export function wheelState(wheel: Wheel, related: RelatedEvent[], posterId: string): WheelState {
	const state: WheelState = { spins: [wheel.spin], ended: false };
	for (const ev of related) {
		if (ev.type === END_TYPE && ev.senderId === posterId) return { ...state, ended: true };
		const spin = ev.type === SPIN_TYPE && toSpin(ev.content.spin, wheel.options.length);
		if (spin) {
			state.spins.push(spin);
			state.last = ev;
		}
	}
	return state;
}

/** Posts a wheel in the chat, with its result decided here. */
export async function postWheel(
	roomId: string,
	question: string,
	options: string[]
): Promise<void> {
	const spin = randomSpin(options.length);
	const result = options[spin.index];
	// The SDK only knows its own msgtypes, hence the casts.
	await getClient().sendEvent(
		roomId,
		'm.room.message' as never,
		{
			msgtype: WHEEL_MSGTYPE,
			// What other clients, e.g. Element, show instead.
			body: `🎡 ${question ? question + ' ' : ''}(${options.join(' / ')}) → ${result}`,
			question,
			options,
			spin
		} as never
	);
}
