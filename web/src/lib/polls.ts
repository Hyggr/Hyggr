// Polls in an event's chat: standard Matrix polls (m.poll.start, .response and
// .end), so Element and other clients show them too. One answer per person,
// or any number of them when the poll allows more (max_selections), and
// everyone sees the results. Who started a poll can add answers to it later,
// with a standard edit (m.replace), also after people have voted.

import {
	M_POLL_END,
	M_POLL_KIND_DISCLOSED,
	M_POLL_RESPONSE,
	M_POLL_START,
	M_TEXT,
	PollEvent,
	RelationType,
	type MatrixEvent,
	type Poll,
	type Relations,
	type Room,
	type TimelineEvents
} from 'matrix-js-sdk';
// The SDK's builders for poll events aren't exported from its index.
import { PollEndEvent } from 'matrix-js-sdk/lib/extensible_events_v1/PollEndEvent';
import { PollResponseEvent } from 'matrix-js-sdk/lib/extensible_events_v1/PollResponseEvent';
import {
	PollAnswerSubevent,
	PollStartEvent
} from 'matrix-js-sdk/lib/extensible_events_v1/PollStartEvent';
import { getClient } from './matrix.svelte.ts';

// The same limits as Element, so polls look the same there.
export const MAX_ANSWERS = 20;
export const MAX_TEXT_LENGTH = 340;

/** A poll in the chat, with the votes so far. */
export interface PollInfo {
	question: string;
	answers: { id: string; text: string }[];
	/** How many answers each person may pick: 1, or more for a multiple-choice poll. */
	maxSelections: number;
	/** Votes per answer, in the order of answers. */
	votes: number[];
	/** How many people voted. Less than the votes when people pick more than one answer. */
	voters: number;
	/** Indexes of your answers; empty if you haven't voted. */
	mine: number[];
	/** Ended polls show their final result and take no more votes. */
	ended: boolean;
	/** Whether you may end it: you started it and it's still open. */
	canEnd: boolean;
	/** Whether you may add an answer: as canEnd, and it's on the server and in the loaded chat. */
	canAddAnswer: boolean;
}

/** Whether an event of this type starts a poll. */
export const isPollStart = (type: string) => M_POLL_START.matches(type);

/** A poll start event's content, parsed by the SDK. Throws if it's malformed. */
const parseStart = (type: string, content: object) =>
	new PollStartEvent({ type, content } as ConstructorParameters<typeof PollStartEvent>[0]);

/** The question and answers of a poll start event, or undefined if it's malformed. */
export function toPoll(type: string, content: object): PollInfo | undefined {
	try {
		const start = parseStart(type, content);
		const answers = start.answers.map((a) => ({ id: a.id, text: a.text }));
		return {
			question: start.question.text,
			answers,
			maxSelections: start.maxSelections,
			votes: answers.map(() => 0),
			voters: 0,
			mine: [],
			ended: false,
			canEnd: false,
			canAddAnswer: false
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
				// The SDK takes an edit of a poll for a poll of its own.
				if (watched.has(poll) || poll.rootEvent.isRelation(RelationType.Replace)) continue;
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

		/**
		 * Adds the votes so far, and whether it has ended, to a poll from toPoll.
		 * `sent`: it's on the server, not still being sent.
		 */
		withVotes(room: Room, id: string, poll: PollInfo, own: boolean, sent: boolean): PollInfo {
			const ended = room.polls.get(id)?.isEnded ?? false;
			const relations = responses.get(id);
			const counted = relations ? tally(relations, poll, getClient().getSafeUserId()) : {};
			const canEnd = own && !ended;
			return {
				...poll,
				...counted,
				ended,
				canEnd,
				// addPollAnswer edits the poll as the loaded chat has it.
				canAddAnswer:
					canEnd && sent && poll.answers.length < MAX_ANSWERS && !!room.findEventById(id)
			};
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

/**
 * Counts each person's newest response, the way Element does. Answers past
 * the poll's max_selections are ignored, as the spec says.
 */
function tally(
	relations: Relations,
	{ answers, maxSelections }: Pick<PollInfo, 'answers' | 'maxSelections'>,
	me: string
): Pick<PollInfo, 'votes' | 'voters' | 'mine'> {
	const newest = new Map<string, MatrixEvent>();
	for (const ev of relations.getRelations()) {
		const sender = ev.getSender();
		if (!sender || !M_POLL_RESPONSE.matches(ev.getType())) continue;
		const seen = newest.get(sender);
		if (!seen || seen.getTs() < ev.getTs()) newest.set(sender, ev);
	}
	const votes = answers.map(() => 0);
	let voters = 0;
	let mine: number[] = [];
	for (const [sender, ev] of newest) {
		const content = M_POLL_RESPONSE.findIn<{ answers?: unknown }>(ev.getContent());
		const ids = Array.isArray(content?.answers) ? content.answers.slice(0, maxSelections) : [];
		const picked = [
			...new Set(ids.map((id) => answers.findIndex((a) => a.id === id)).filter((i) => i >= 0))
		];
		// No valid answer: they took their vote back.
		if (!picked.length) continue;
		voters++;
		for (const i of picked) votes[i]++;
		if (sender === me) mine = picked;
	}
	return { votes, voters, mine };
}

/** Starts a poll in the chat. `multiple`: people may pick any number of the answers. */
export async function startPoll(
	roomId: string,
	question: string,
	answers: string[],
	multiple = false
): Promise<void> {
	const ev = PollStartEvent.from(
		question,
		answers,
		M_POLL_KIND_DISCLOSED,
		multiple ? answers.length : 1
	).serialize();
	await getClient().sendEvent(
		roomId,
		M_POLL_START.name,
		ev.content as TimelineEvents[typeof M_POLL_START.name]
	);
}

/**
 * Adds an answer to a poll you started, as an edit of it. The answers already
 * there keep their IDs, so the votes for them still count, also in Element.
 * A multiple-choice poll stays one where any number can be picked.
 */
export async function addPollAnswer(roomId: string, pollId: string, text: string) {
	const client = getClient();
	// The poll as it is now, with any earlier edits.
	const ev = client.getRoom(roomId)?.findEventById(pollId);
	if (!ev) throw new Error('The poll is no longer in the loaded chat.');
	const start = parseStart(ev.getType(), ev.getContent());
	const answers = [...start.answers, PollAnswerSubevent.from(crypto.randomUUID(), text)];
	const question = start.question.text;
	const poll = {
		[M_POLL_START.name]: {
			question: start.question.serialize().content,
			kind: start.rawKind,
			// "Any number" stays any number; a smaller limit stays as it was.
			max_selections:
				start.maxSelections > 1 && start.maxSelections >= start.answers.length
					? answers.length
					: start.maxSelections,
			answers: answers.map((a) => a.serialize().content)
		},
		// What clients that don't know polls show.
		[M_TEXT.name]: `${question}\n${answers.map((a, i) => `${i + 1}. ${a.text}`).join('\n')}`
	};
	// An edit has the type of the event it replaces.
	await client.sendEvent(
		roomId,
		ev.getType() as typeof M_POLL_START.name,
		{
			...poll,
			'm.new_content': poll,
			'm.relates_to': { rel_type: RelationType.Replace, event_id: pollId }
		} as unknown as TimelineEvents[typeof M_POLL_START.name]
	);
}

/** Votes for these answers, replacing your earlier vote. None takes your vote back. */
export async function votePoll(roomId: string, pollId: string, answerIds: string[]) {
	const ev = PollResponseEvent.from(answerIds, pollId).serialize();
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
