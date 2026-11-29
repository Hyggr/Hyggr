// Polls in an event's chat: standard Matrix polls (m.poll.start, .response and
// .end), so Element and other clients show them too. One answer per person,
// and everyone sees the results.

import {
	M_POLL_END,
	M_POLL_KIND_DISCLOSED,
	M_POLL_RESPONSE,
	M_POLL_START,
	PollEvent,
	type MatrixEvent,
	type Poll,
	type Relations,
	type Room,
	type TimelineEvents
} from 'matrix-js-sdk';
// The SDK's builders for poll events aren't exported from its index.
import { PollEndEvent } from 'matrix-js-sdk/lib/extensible_events_v1/PollEndEvent';
import { PollResponseEvent } from 'matrix-js-sdk/lib/extensible_events_v1/PollResponseEvent';
import { PollStartEvent } from 'matrix-js-sdk/lib/extensible_events_v1/PollStartEvent';
import { getClient } from './matrix.svelte.ts';

/** A poll in the chat, with the votes so far. */
export interface PollInfo {
	question: string;
	answers: { id: string; text: string }[];
	/** Votes per answer, in the order of answers. */
	votes: number[];
	/** Index of your answer, or null. */
	mine: number | null;
	/** Ended polls show their final result and take no more votes. */
	ended: boolean;
	/** Whether you may end it: you started it and it's still open. */
	canEnd: boolean;
}

/** Whether an event of this type starts a poll. */
export const isPollStart = (type: string) => M_POLL_START.matches(type);

/** The question and answers of a poll start event, or undefined if it's malformed. */
export function toPoll(type: string, content: object): PollInfo | undefined {
	try {
		const start = new PollStartEvent({ type, content } as ConstructorParameters<
			typeof PollStartEvent
		>[0]);
		const answers = start.answers.map((a) => ({ id: a.id, text: a.text }));
		return {
			question: start.question.text,
			answers,
			votes: answers.map(() => 0),
			mine: null,
			ended: false,
			canEnd: false
		};
	} catch {
		return undefined;
	}
}

/**
 * Follows the responses to the polls in a room. The SDK's Poll model collects
 * them (fetching older ones from the server); each poll is watched once, and
 * onChange runs whenever a poll appears, gets a response or ends.
 */
export function watchPolls(onChange: () => void) {
	const responses = new Map<string, Relations>();
	const watched = new Map<Poll, (relations: Relations) => void>();
	let watchedRoom: Room | null = null;

	return {
		/** Starts following the room's polls, including ones that show up later. */
		watch(room: Room) {
			if (watchedRoom !== room) {
				watchedRoom?.off(PollEvent.New, onChange);
				room.on(PollEvent.New, onChange);
				watchedRoom = room;
			}
			for (const poll of room.polls.values()) {
				if (watched.has(poll)) continue;
				const onResponses = (relations: Relations) => {
					responses.set(poll.pollId, relations);
					onChange();
				};
				watched.set(poll, onResponses);
				poll.on(PollEvent.Responses, onResponses);
				poll.on(PollEvent.End, onChange);
				poll
					.getResponses()
					.then(onResponses)
					.catch(() => {
						// Couldn't fetch the responses: the poll shows no votes yet.
					});
			}
		},

		/** Adds the votes so far, and whether it has ended, to a poll from toPoll. */
		withVotes(room: Room, id: string, poll: PollInfo, own: boolean): PollInfo {
			const ended = room.polls.get(id)?.isEnded ?? false;
			const relations = responses.get(id);
			const counted = relations ? tally(relations, poll.answers, getClient().getSafeUserId()) : {};
			return { ...poll, ...counted, ended, canEnd: own && !ended };
		},

		close() {
			watchedRoom?.off(PollEvent.New, onChange);
			for (const [poll, onResponses] of watched) {
				poll.off(PollEvent.Responses, onResponses);
				poll.off(PollEvent.End, onChange);
			}
		}
	};
}

/** Counts each person's newest response, the way Element does. */
function tally(
	relations: Relations,
	answers: PollInfo['answers'],
	me: string
): Pick<PollInfo, 'votes' | 'mine'> {
	const newest = new Map<string, MatrixEvent>();
	for (const ev of relations.getRelations()) {
		const sender = ev.getSender();
		if (!sender || !M_POLL_RESPONSE.matches(ev.getType())) continue;
		const seen = newest.get(sender);
		if (!seen || seen.getTs() < ev.getTs()) newest.set(sender, ev);
	}
	const votes = answers.map(() => 0);
	let mine: number | null = null;
	for (const [sender, ev] of newest) {
		const content = M_POLL_RESPONSE.findIn<{ answers?: unknown }>(ev.getContent());
		const id = Array.isArray(content?.answers) ? content.answers[0] : undefined;
		const i = answers.findIndex((a) => a.id === id);
		// No valid answer: they took their vote back.
		if (i < 0) continue;
		votes[i]++;
		if (sender === me) mine = i;
	}
	return { votes, mine };
}

/** Starts a poll in the chat. */
export async function startPoll(
	roomId: string,
	question: string,
	answers: string[]
): Promise<void> {
	const ev = PollStartEvent.from(question, answers, M_POLL_KIND_DISCLOSED).serialize();
	await getClient().sendEvent(
		roomId,
		M_POLL_START.name,
		ev.content as TimelineEvents[typeof M_POLL_START.name]
	);
}

/** Votes for an answer, replacing your earlier vote. Null takes your vote back. */
export async function votePoll(roomId: string, pollId: string, answerId: string | null) {
	const ev = PollResponseEvent.from(answerId ? [answerId] : [], pollId).serialize();
	// m.poll.response isn't in the SDK's list of event types.
	await getClient().sendEvent(roomId, ev.type as keyof TimelineEvents, ev.content as never);
}

/** Ends a poll you started: it then shows the final result. */
export async function endPoll(roomId: string, pollId: string): Promise<void> {
	const ev = PollEndEvent.from(pollId, 'The poll has ended.').serialize();
	await getClient().sendEvent(
		roomId,
		M_POLL_END.name,
		ev.content as TimelineEvents[typeof M_POLL_END.name]
	);
}
