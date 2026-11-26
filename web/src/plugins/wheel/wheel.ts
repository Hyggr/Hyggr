// A wheel is one chat message (m.room.message with msgtype "hyggr.wheel"):
// its question, options and result, decided by the phone that posts it. Like
// the prototype's random pick: no more events after that. Everyone sees the
// same spin, and replaying it only animates it again on your own phone.

import { randomSpin, type WheelSpin } from '../../components/spinWheel.svelte';
import { getClient } from '../../lib/matrix.svelte.ts';

export const WHEEL_MSGTYPE = 'hyggr.wheel';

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
	const s = content?.spin as Partial<WheelSpin> | undefined;
	if (
		!options.every((o): o is string => typeof o === 'string') ||
		options.length < MIN_OPTIONS ||
		options.length > MAX_OPTIONS ||
		!s ||
		!Number.isInteger(s.index) ||
		s.index! < 0 ||
		s.index! >= options.length ||
		!Number.isInteger(s.jitter) ||
		!Number.isInteger(s.turns)
	) {
		return null;
	}
	const question = typeof content?.question === 'string' ? content.question : '';
	return {
		question,
		options: options as string[],
		spin: { index: s.index!, jitter: s.jitter!, turns: s.turns! }
	};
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
