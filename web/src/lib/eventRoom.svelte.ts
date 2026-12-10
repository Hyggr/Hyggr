// One event's room, opened on the event page: its details, chat, pinned
// messages and who's coming, kept up to date as the Matrix client syncs.

import {
	ClientEvent,
	Direction,
	EventStatus,
	EventType,
	MatrixError,
	MatrixEventEvent,
	MsgType,
	ReceiptType,
	RelationType,
	RoomEvent,
	RoomStateEvent,
	type MatrixClient,
	type MatrixEvent,
	type Room
} from 'matrix-js-sdk';
import type { RSVPStatus } from '../components/RSVPBadge.svelte';
import { api, type Participant } from './api.ts';
import { isPollStart, toPoll, watchPolls, type PollInfo } from './polls.ts';
import { watchRelated, type RelatedEvent } from './relations.ts';
import {
	eventDetails,
	getClient,
	HYGGR_EVENT,
	matrix,
	type EventContent,
	type EventDetails
} from './matrix.svelte.ts';
import { UserError } from './errors.ts';
import {
	announceChange,
	describeChange,
	EVENT_CHANGE,
	parseChange,
	type EventChange
} from './eventChange.ts';

/** The state event holding one person's answer. Its state key is their user ID. */
export const HYGGR_RSVP = 'hyggr.rsvp';

/** The power level of the organiser who created an event (the server's matrix.CreatorLevel). */
const CREATOR_LEVEL = 100;

/** Answers someone can give before the event. */
export type Answer = Extract<RSVPStatus, 'going' | 'maybe' | 'cant-go'>;
export const ANSWERS: Answer[] = ['going', 'maybe', 'cant-go'];

/** The content of a "hyggr.rsvp" state event. Empty once the answer is taken back. */
export interface RsvpContent {
	status?: Answer;
	/** The event details' version this answer was given for. */
	version?: number;
}

declare module 'matrix-js-sdk' {
	interface StateEvents {
		[HYGGR_RSVP]: RsvpContent;
		[HYGGR_EVENT]: EventContent;
	}
}

export interface ChatMessage {
	id: string;
	senderId: string;
	senderName: string;
	body: string;
	ts: number;
	/**
	 * When it was sent by this device's clock, worked out from its age on the
	 * server, so it can be compared with Date.now() whatever the clocks say.
	 */
	localTs: number;
	own: boolean;
	/** sending: not on the server yet. failed: tap to retry. */
	state: 'sent' | 'sending' | 'failed';
	/** Pinned to the top of the chat by an organiser. */
	pinned: boolean;
	/** Set when the message is a poll (m.poll.start); body is then its question. */
	poll?: PollInfo;
	/**
	 * Set for Hyggr's own kinds of messages (msgtype "hyggr.*"), which plugins
	 * show (web/src/plugins). body is then the plain-text fallback.
	 */
	custom?: {
		msgtype: string;
		content: Record<string, unknown>;
		/**
		 * Its follow-ups (events of type "<msgtype>.*" referring to it), oldest
		 * first. Empty until it's on the server. See lib/relations.ts.
		 */
		related: RelatedEvent[];
	};
	/**
	 * Set when it's shown as a row of its own rather than a bubble: a plugin
	 * follow-up (Plugin.notices), e.g. a wheel spun again, or a change to the
	 * date or place. body is then what the sender did.
	 */
	notice?: {
		/** The message it follows up, if any. */
		parentId?: string;
	};
	/** Set when this device can't decrypt it, e.g. it's older than the device. */
	undecryptable?: true;
}

export interface Rsvp {
	userId: string;
	name: string;
	status: Answer;
	/** Answered before the date or place last changed. */
	outdated: boolean;
}

/** Runs an action and reports its error, if it throws, on the event page. Passed down to its parts. */
export type ReportErrors = (action: () => Promise<void>) => Promise<void>;

export interface EventRoom {
	/** loading: waiting for the first sync. missing: not in this room or it isn't an event. */
	status: 'loading' | 'ready' | 'missing';
	membership: 'join' | 'invite' | null;
	details: EventDetails | null;
	messages: ChatMessage[];
	/**
	 * The pinned messages, newest pin first: whole messages, so a pinned poll or
	 * plugin message (e.g. a bring-list) works the same as in the chat. Also
	 * ones older than the loaded chat, fetched from the server.
	 */
	pinned: ChatMessage[];
	rsvps: Rsvp[];
	myRsvp: Rsvp | null;
	/**
	 * Messages from others after your read receipt, which the chat sends as you
	 * read it: how many, and the first one's ID.
	 */
	unread: { count: number; first: string | null };
	/** Older messages can still be fetched from the server. */
	hasOlder: boolean;
	loadingOlder: boolean;
	/** Whether you may change the event's details. */
	canEdit: boolean;
	/** Whether you may delete the event: only the organiser who created it. */
	canDelete: boolean;
	/** The event's picture (the room avatar) as an mxc:// URL. */
	picture: string | null;
	/** Whether you may change the picture. */
	canChangePicture: boolean;
	/** Whether you may pin and unpin messages. */
	canPin: boolean;
	/** Whether you may remove participants (not other organisers). */
	canRemoveParticipants: boolean;
	/** Everyone who may change the event's details, e.g. the organiser who created it. */
	organizers: string[];
	/** Whether you may delete your own messages, and other people's (organisers). */
	canDeleteOwnMessages: boolean;
	canDeleteOthersMessages: boolean;
	/** Your name in this event. */
	myName: string;
	/** Your user ID. */
	myUserId: string;
	/**
	 * The link others can join the event with, from the Hyggr server. Null until
	 * you've joined and it has loaded, or if the event has none.
	 */
	inviteLink: string | null;
	/**
	 * The names on the participant list, oldest first, from the Hyggr server.
	 * Empty until you've joined and it has loaded.
	 */
	guests: Participant[];
	/** The organiser who created the event: always a participant, though never on the list. */
	organizer: Participant | null;
	/**
	 * Everyone who has joined the room, apart from the Hyggr bot. Includes
	 * those who joined with their own account, who are never on the list.
	 */
	members: Participant[];
}

/**
 * Follows the room with this ID. Returns the reactive state and a function
 * that stops following it. Call it again after the client (re)starts.
 * `followUpMsgtypes`: the msgtypes of plugin messages that can have follow-ups;
 * only theirs are fetched from the server. `notices`: the follow-up types that
 * also show as rows of their own, with what the sender did (Plugin.notices).
 */
export function openEventRoom(
	roomId: string,
	followUpMsgtypes: string[] = [],
	notices: Record<string, string> = {}
): { room: EventRoom; close: () => void } {
	const state = $state<EventRoom>({
		status: 'loading',
		membership: null,
		details: null,
		messages: [],
		pinned: [],
		rsvps: [],
		myRsvp: null,
		unread: { count: 0, first: null },
		hasOlder: false,
		loadingOlder: false,
		canEdit: false,
		canDelete: false,
		picture: null,
		canChangePicture: false,
		canPin: false,
		canRemoveParticipants: false,
		organizers: [],
		canDeleteOwnMessages: false,
		canDeleteOthersMessages: false,
		myName: '',
		myUserId: '',
		inviteLink: null,
		guests: [],
		organizer: null,
		members: []
	});

	let client: MatrixClient;
	try {
		client = getClient();
	} catch {
		return { room: state, close: () => {} };
	}

	// The invite link and the participant list are asked for after you've
	// joined: the server only gives them to people in the room.
	let serverRequested = false;
	let closed = false;
	function fetchFromServer() {
		serverRequested = true;
		const token = client.getAccessToken();
		if (!token) return;
		api
			.roomInvite(roomId, token)
			.then((res) => {
				if (!closed) state.inviteLink = res.inviteLink;
			})
			.catch(() => {
				// No link for this event, or the server couldn't be reached: the
				// page just doesn't show one.
			});
		fetchGuests();
	}

	// Room members the participant list was fetched after. Someone new, e.g. a
	// guest who added their own name through the invite link, is invited to the
	// room by the server, so the list is fetched again then.
	const knownMembers = new Set<string>();
	function newMembers(room: Room): boolean {
		let found = false;
		for (const m of room.getMembers()) {
			if (knownMembers.has(m.userId)) continue;
			knownMembers.add(m.userId);
			found = true;
		}
		return found;
	}

	function fetchGuests() {
		const token = client.getAccessToken();
		if (!token) return;
		// Names added on this page while the list loads are kept. Others not in
		// the answer were taken off the list, e.g. claimed by someone.
		const before = new Set(state.guests.map((g) => g.userId));
		api
			.listGuests(roomId, token)
			.then((res) => {
				if (closed) return;
				const added = state.guests.filter(
					(g) => !before.has(g.userId) && !res.guests.some((r) => r.userId === g.userId)
				);
				state.guests = [...res.guests, ...added];
			})
			.catch(() => {
				// The server couldn't be reached: only people who answered are shown.
			});
	}

	// Pinned events not in the loaded timeline, fetched once each. Null while fetching.
	const fetchedPins = new Map<string, MatrixEvent | null>();

	const polls = watchPolls(() => update());
	const related = watchRelated(() => update());

	let membersRequested = false;
	// Where each event is in the loaded chat, by ID, as of the last update.
	let order = new Map<string, number>();
	const update = () => {
		const room = client.getRoom(roomId);
		const details = room && eventDetails(room);
		const membership = room?.getMyMembership();
		if (!room || !details || (membership !== 'join' && membership !== 'invite')) {
			// Before the first sync finishes the room just isn't known yet.
			state.status = client.isInitialSyncComplete() ? 'missing' : 'loading';
			return;
		}
		state.status = 'ready';
		state.membership = membership;
		state.details = details;
		const me = client.getSafeUserId();
		state.canEdit = room.currentState.maySendStateEvent('hyggr.event', me);
		state.canDelete = (room.getMember(me)?.powerLevel ?? 0) >= CREATOR_LEVEL;
		state.canChangePicture = room.currentState.maySendStateEvent(EventType.RoomAvatar, me);
		state.canPin = room.currentState.maySendStateEvent(EventType.RoomPinnedEvents, me);
		state.canRemoveParticipants = room.currentState.hasSufficientPowerLevelFor(
			'kick',
			room.getMember(me)?.powerLevel ?? 0
		);
		state.organizers = organizers(room);
		state.canDeleteOwnMessages = room.currentState.maySendEvent(EventType.RoomRedaction, me);
		state.canDeleteOthersMessages =
			state.canDeleteOwnMessages &&
			room.currentState.hasSufficientPowerLevelFor('redact', room.getMember(me)?.powerLevel ?? 0);
		state.picture = room.getMxcAvatarUrl();
		state.myName = room.getMember(me)?.name ?? matrix.displayName;
		state.myUserId = me;
		state.organizer = details.organizer
			? {
					userId: details.organizer,
					name: room.getMember(details.organizer)?.name ?? details.organizer
				}
			: null;
		state.rsvps = rsvps(room, details);
		state.myRsvp = state.rsvps.find((r) => r.userId === client.getUserId()) ?? null;
		if (membership !== 'join') return;
		state.members = joinedMembers(room);
		// Members are lazy-loaded: only those who have spoken come with the sync.
		if (!membersRequested) {
			membersRequested = true;
			room
				.loadMembersIfNeeded()
				.then(() => !closed && update())
				.catch(() => {
					// Tried again on the next update.
					membersRequested = false;
				});
		}
		if (!serverRequested) {
			newMembers(room);
			fetchFromServer();
		} else if (newMembers(room)) fetchGuests();
		polls.watch(room);
		const ids = pinnedIds(room);
		// Messages still being sent go last, after everything on the server.
		const events = [...room.getLiveTimeline().getEvents(), ...room.getPendingEvents()];
		// Where each event is in the chat, for ordering plugin follow-ups.
		order = new Map(events.map((ev, i) => [ev.getId() ?? '', i]));
		// Adds what only the room knows: pinned, a poll's votes, a plugin's follow-ups.
		const withRoom = (m: ChatMessage): ChatMessage => ({
			...m,
			pinned: ids.includes(m.id),
			poll: m.poll && polls.withVotes(room, m.id, m.poll, m.own, m.state === 'sent'),
			custom: m.custom && {
				...m.custom,
				// Only messages on the server can have follow-ups.
				related:
					m.state === 'sent' && followUpMsgtypes.includes(m.custom.msgtype)
						? related.get(room, m.id, m.custom.msgtype, order)
						: []
			}
		});
		const messages = events
			.map((ev) => toMessage(client, room, ev, notices))
			.filter((m) => m !== null)
			.map(withRoom);
		state.messages = messages;
		state.unread = unread(room, me, messages, order);
		state.hasOlder = hasOlder(room);
		state.pinned = pinned(room, ids, messages, withRoom);
	};

	function pinned(
		room: Room,
		ids: string[],
		messages: ChatMessage[],
		withRoom: (m: ChatMessage) => ChatMessage
	): ChatMessage[] {
		const out: ChatMessage[] = [];
		// Newest pin first, like Element.
		for (const id of [...ids].reverse()) {
			const inChat = messages.find((m) => m.id === id);
			if (inChat) {
				out.push(inChat);
				continue;
			}
			const ev = room.findEventById(id) ?? fetchedPins.get(id);
			const msg = ev && toMessage(client, room, ev, notices);
			if (msg) {
				// A fetched event has no member attached, so look up the sender's name.
				const senderName = room.getMember(msg.senderId)?.name ?? msg.senderName;
				out.push(withRoom({ ...msg, senderName }));
			} else if (!fetchedPins.has(id)) fetchPin(id);
		}
		return out;
	}

	/** Fetches a pin from the server. An earlier copy stays shown meanwhile. */
	function fetchPin(id: string) {
		if (!fetchedPins.get(id)) fetchedPins.set(id, null);
		client
			.fetchRoomEvent(roomId, id)
			.then((raw) => {
				if (closed) return;
				// The mapper decrypts an encrypted one; onDecrypted updates the page then.
				const ev = client.getEventMapper()(raw);
				fetchedPins.set(id, ev);
				// A poll outside the loaded chat isn't in room.polls: add it, so its
				// votes are fetched and counted (PollEvent.New updates the page).
				void client.getRoom(roomId)?.processPollEvents([ev]);
				update();
			})
			.catch(() => {
				// Redacted or not visible to us: leave it out.
			});
	}

	const onTimeline = (_ev: MatrixEvent, room: Room | undefined) => {
		if (room?.roomId === roomId) update();
	};
	const onLive = (ev: MatrixEvent, room: Room | undefined) => {
		if (room?.roomId !== roomId) return;
		// A fetched pin isn't in the loaded chat, so the SDK doesn't apply its
		// edits (e.g. a poll's added answers). Fetched again, the server sends it
		// with its newest edit.
		const target = ev.isRelation(RelationType.Replace) ? ev.relationEventId : undefined;
		if (target && fetchedPins.get(target)) fetchPin(target);
		update();
	};
	// Receipts only change what's unread, and arrive far more often than messages.
	const onReceipt = (_ev: MatrixEvent, room: Room) => {
		if (room.roomId === roomId && state.status === 'ready')
			state.unread = unread(room, client.getSafeUserId(), state.messages, order);
	};
	const onMembership = (room: Room) => {
		if (room.roomId === roomId) update();
	};
	const onState = (ev: MatrixEvent) => {
		if (ev.getRoomId() === roomId) update();
	};
	// Encrypted messages are decrypted a moment after they arrive.
	const onDecrypted = (ev: MatrixEvent) => {
		if (ev.getRoomId() === roomId) update();
	};

	client.on(RoomEvent.Timeline, onLive);
	client.on(RoomEvent.LocalEchoUpdated, onTimeline);
	client.on(RoomEvent.Redaction, onTimeline);
	client.on(RoomEvent.Receipt, onReceipt);
	client.on(RoomEvent.MyMembership, onMembership);
	client.on(RoomStateEvent.Events, onState);
	client.on(ClientEvent.Room, update);
	client.on(ClientEvent.Sync, update);
	client.on(MatrixEventEvent.Decrypted, onDecrypted);
	update();

	return {
		room: state,
		close: () => {
			closed = true;
			client.off(RoomEvent.Timeline, onLive);
			client.off(RoomEvent.LocalEchoUpdated, onTimeline);
			client.off(RoomEvent.Redaction, onTimeline);
			client.off(RoomEvent.Receipt, onReceipt);
			client.off(RoomEvent.MyMembership, onMembership);
			client.off(RoomStateEvent.Events, onState);
			client.off(ClientEvent.Room, update);
			client.off(ClientEvent.Sync, update);
			client.off(MatrixEventEvent.Decrypted, onDecrypted);
			polls.close();
			related.close();
		}
	};
}

function toMessage(
	client: MatrixClient,
	room: Room,
	ev: MatrixEvent,
	notices: Record<string, string>
): ChatMessage | null {
	// An edit changes the message it replaces (its getContent()), so it isn't a message of its own.
	if (ev.isRedacted() || ev.isRelation(RelationType.Replace)) return null;
	const type = ev.getType();
	let body: string;
	let poll: PollInfo | undefined;
	let custom: ChatMessage['custom'];
	let notice: ChatMessage['notice'];
	let undecryptable: true | undefined;
	if (ev.isDecryptionFailure()) {
		// Usually this device never got the key, e.g. the message was sent before
		// it joined. The SDK then makes it a text message with its error as body.
		// Its relation isn't encrypted: one on another event, e.g. a vote, isn't a message.
		const relType = ev.getRelation()?.rel_type;
		if (relType === RelationType.Reference || relType === RelationType.Annotation) return null;
		body = "🔒 A message you can't read";
		undecryptable = true;
	} else if (Object.hasOwn(notices, type)) {
		const relation = ev.getRelation();
		if (relation?.rel_type !== RelationType.Reference || !relation.event_id) return null;
		body = notices[type];
		notice = { parentId: relation.event_id };
	} else if (isPollStart(type)) {
		poll = toPoll(type, ev.getContent());
		if (!poll) return null;
		body = poll.question;
	} else if (type === EventType.RoomMessage) {
		const content = ev.getContent();
		if (typeof content.body !== 'string') return null;
		body = content.msgtype === MsgType.Emote ? `* ${content.body}` : content.body;
		if (content.msgtype === EVENT_CHANGE) {
			// Anyone can send one; only those who may change the details are believed.
			const sender = ev.getSender();
			const change = parseChange(content);
			if (!change || !sender || !room.currentState.maySendStateEvent(HYGGR_EVENT, sender)) {
				return null;
			}
			body = describeChange(change);
			notice = {};
		} else if (typeof content.msgtype === 'string' && content.msgtype.startsWith('hyggr.')) {
			custom = { msgtype: content.msgtype, content, related: [] };
		}
	} else if (type === EventType.RoomMessageEncrypted) {
		body = '🔒 Decrypting...';
	} else {
		return null;
	}
	const senderId = ev.getSender() ?? '';
	return {
		id: ev.getId() ?? ev.getTxnId() ?? '',
		senderId,
		senderName: ev.sender?.name ?? senderId,
		body,
		ts: ev.getTs(),
		localTs: ev.localTimestamp,
		own: senderId === client.getUserId(),
		pinned: false,
		poll,
		custom,
		notice,
		undecryptable,
		state:
			ev.status === EventStatus.NOT_SENT
				? 'failed'
				: ev.status && ev.status !== EventStatus.SENT
					? 'sending'
					: 'sent'
	};
}

/**
 * Messages from others after your read receipt. None while there's no receipt
 * in the loaded chat, e.g. in an event you've never opened the chat of.
 */
function unread(
	room: Room,
	me: string,
	messages: ChatMessage[],
	order: Map<string, number>
): EventRoom['unread'] {
	const readUpTo = room.getEventReadUpTo(me);
	let readAt = readUpTo === null ? undefined : order.get(readUpTo);
	// A receipt older than the loaded chat: everything loaded came after it.
	if (readAt === undefined && readUpTo !== null && hasOlder(room)) readAt = -1;
	if (readAt === undefined) return { count: 0, first: null };
	const after = messages.filter(
		(m) => !m.own && m.state === 'sent' && (order.get(m.id) ?? -1) > readAt
	);
	return { count: after.length, first: after[0]?.id ?? null };
}

/** Sends a read receipt for the newest event in the chat, unless it's read already. */
export async function markRead(roomId: string): Promise<void> {
	const client = getClient();
	const room = client.getRoom(roomId);
	const newest = room?.getLiveTimeline().getEvents().at(-1);
	const id = newest?.getId();
	if (!room || !newest || !id || room.hasUserReadEvent(client.getSafeUserId(), id)) return;
	await client.sendReadReceipt(newest, ReceiptType.Read, true);
}

/** Those whose power level lets them change the event's details. */
function organizers(room: Room): string[] {
	const levels = room.currentState.getStateEvents(EventType.RoomPowerLevels, '')?.getContent();
	const needed = levels?.events?.[HYGGR_EVENT] ?? levels?.state_default ?? 50;
	return Object.entries((levels?.users ?? {}) as Record<string, number>)
		.filter(([, level]) => level >= needed)
		.map(([userId]) => userId);
}

/** The IDs of the room's pinned events, oldest pin first. */
function pinnedIds(room: Room): string[] {
	const ids: unknown = room.currentState
		.getStateEvents(EventType.RoomPinnedEvents, '')
		?.getContent().pinned;
	return toIds(ids);
}

function toIds(ids: unknown): string[] {
	return Array.isArray(ids) ? ids.filter((x) => typeof x === 'string') : [];
}

/**
 * Everyone taking part: the organiser, the names on the list, then anyone
 * else who has joined or answered, each once.
 */
export function participants(room: EventRoom): Participant[] {
	const byId = new Map<string, Participant>();
	for (const p of [
		...(room.organizer ? [room.organizer] : []),
		...room.guests,
		...room.members,
		...room.rsvps.map(({ userId, name }) => ({ userId, name }))
	])
		if (!byId.has(p.userId)) byId.set(p.userId, p);
	return [...byId.values()];
}

function joinedMembers(room: Room): Participant[] {
	// The bot creates every event room and stays in it.
	const bot = room.currentState.getStateEvents(EventType.RoomCreate, '')?.getSender();
	return room
		.getJoinedMembers()
		.filter((m) => m.userId !== bot)
		.map((m) => ({ userId: m.userId, name: m.name }));
}

function rsvps(room: Room, details: EventDetails): Rsvp[] {
	const out: Rsvp[] = [];
	for (const ev of room.currentState.getStateEvents(HYGGR_RSVP)) {
		const userId = ev.getStateKey();
		const content = ev.getContent() as RsvpContent;
		// Only count answers from people still in the event.
		if (!userId || room.getMember(userId)?.membership !== 'join') continue;
		if (!content.status || !ANSWERS.includes(content.status)) continue;
		out.push({
			userId,
			name: room.getMember(userId)?.name ?? userId,
			status: content.status,
			outdated: (content.version ?? 0) < (details.version ?? 0)
		});
	}
	out.sort(
		(a, b) => ANSWERS.indexOf(a.status) - ANSWERS.indexOf(b.status) || a.name.localeCompare(b.name)
	);
	return out;
}

/** Sends a chat message. It shows up straight away as "sending". */
export async function sendMessage(roomId: string, body: string): Promise<void> {
	await getClient().sendTextMessage(roomId, body);
}

/** Tries again to send a message that failed. */
export async function resendMessage(roomId: string, id: string): Promise<void> {
	const client = getClient();
	const ev = client
		.getRoom(roomId)
		?.getPendingEvents()
		.find((e) => e.getId() === id || e.getTxnId() === id);
	const room = client.getRoom(roomId);
	if (ev && room) await client.resendEvent(ev, room);
}

/** Sets your answer for the event's current version, or with null takes it back. */
export async function answer(
	roomId: string,
	status: Answer | null,
	version: number
): Promise<void> {
	const client = getClient();
	const content: RsvpContent = status ? { status, version } : {};
	await client.sendStateEvent(roomId, HYGGR_RSVP, content, client.getSafeUserId());
}

/**
 * Deletes a message for everyone, and unpins it if it was pinned: with the
 * message gone, its pin couldn't be removed any more. The message leaves the
 * chat at once; if the deletion fails, dropFailedSendsWithoutRetry (in
 * matrix.svelte.ts) cancels it and the message comes back.
 */
export async function deleteMessage(roomId: string, eventId: string): Promise<void> {
	const client = getClient();
	await client.redactEvent(roomId, eventId);
	const room = client.getRoom(roomId);
	if (
		room &&
		pinnedIds(room).includes(eventId) &&
		room.currentState.maySendStateEvent(EventType.RoomPinnedEvents, client.getSafeUserId())
	)
		await setPinned(roomId, eventId, false);
}

/**
 * Pins or unpins a message. Only organisers may: the room's power levels
 * reject it from anyone else.
 */
export async function setPinned(roomId: string, eventId: string, pin: boolean): Promise<void> {
	const client = getClient();
	// Read from the server so a pin made just now elsewhere isn't overwritten.
	let current: string[] = [];
	try {
		const content = await client.getStateEvent(roomId, EventType.RoomPinnedEvents, '');
		current = toIds(content.pinned);
	} catch (e) {
		// Nothing has been pinned in this room yet.
		if (!(e instanceof MatrixError && e.errcode === 'M_NOT_FOUND')) throw e;
	}
	if (current.includes(eventId) === pin) return;
	const pinned = pin ? [...current, eventId] : current.filter((id) => id !== eventId);
	await client.sendStateEvent(roomId, EventType.RoomPinnedEvents, { pinned }, '');
}

function hasOlder(r: Room): boolean {
	return r.getLiveTimeline().getPaginationToken(Direction.Backward) !== null;
}

/** Loads a page of older messages. */
export async function loadOlder(room: EventRoom, roomId: string): Promise<void> {
	const client = getClient();
	const r = client.getRoom(roomId);
	if (!r) {
		// Not known (any more): nothing to load, so the chat stops asking.
		room.hasOlder = false;
		return;
	}
	room.loadingOlder = true;
	try {
		await client.scrollback(r, 30);
	} finally {
		// Reaching the start of the room adds no events, so update() doesn't run.
		room.hasOlder = hasOlder(r);
		room.loadingOlder = false;
	}
}

/** Why the file can't be the event's picture, or '' if it can. */
export function pictureError(file: File): string {
	if (!file.type.startsWith('image/')) return 'The picture must be an image file.';
	if (file.size > 10 * 1024 * 1024) return 'The picture can be at most 10 MB.';
	return '';
}

/** Sets the event's picture. Only organisers may. */
export async function setPicture(roomId: string, file: File): Promise<void> {
	const error = pictureError(file);
	if (error) throw new UserError(error);
	const client = getClient();
	const { content_uri } = await client.uploadContent(file, { type: file.type });
	await client.sendStateEvent(roomId, EventType.RoomAvatar, { url: content_uri }, '');
}

/** Removes the event's picture, so its icon shows instead. */
export async function removePicture(roomId: string): Promise<void> {
	await getClient().sendStateEvent(roomId, EventType.RoomAvatar, {}, '');
}

/**
 * Changes your name. Matrix names are per account, so this changes it in all
 * your events.
 */
export async function setMyName(name: string): Promise<void> {
	const trimmed = name.trim();
	if (!trimmed) throw new UserError("Your name can't be empty.");
	if (trimmed.length > 80) throw new UserError('Your name is too long.');
	await getClient().setDisplayName(trimmed);
	matrix.displayName = trimmed;
}

/**
 * Takes someone out of the event: off the participant list and out of the
 * room. Only organisers may, and not other organisers: the server refuses.
 * They can come back through the invite link.
 */
export async function removeParticipant(
	room: EventRoom,
	roomId: string,
	userId: string
): Promise<void> {
	const token = getClient().getAccessToken();
	if (!token) throw new UserError('Sign in to remove participants.');
	await api.removeParticipant(roomId, userId, token);
	room.guests = room.guests.filter((g) => g.userId !== userId);
}

/**
 * Deletes the event for everyone in it, with its chat and invite links. Only
 * the organiser who created it may: the server refuses anyone else.
 */
export async function deleteEvent(roomId: string): Promise<void> {
	const token = getClient().getAccessToken();
	if (!token) throw new UserError('Sign in to delete the event.');
	await api.deleteEvent(roomId, token);
}

// Synapse only serves media to signed-in users, which an <img> can't be, so
// pictures are fetched with the access token and shown from a blob: URL.
const pictures = new Map<string, Promise<string>>();

/** A displayable URL for an mxc:// picture, scaled to about width × height. */
export function pictureUrl(mxc: string, width: number, height: number): Promise<string> {
	const key = `${mxc} ${width}x${height}`;
	let url = pictures.get(key);
	if (!url) {
		url = fetchPicture(mxc, width, height);
		pictures.set(key, url);
		// Let a failed load be tried again later.
		url.catch(() => pictures.delete(key));
	}
	return url;
}

async function fetchPicture(mxc: string, width: number, height: number): Promise<string> {
	const client = getClient();
	const http = client.mxcUrlToHttp(mxc, width, height, 'scale', false, true, true);
	if (!http) throw new Error('Not a picture address');
	const res = await fetch(http, {
		headers: { Authorization: `Bearer ${client.getAccessToken()}` }
	});
	if (!res.ok) throw new Error(`Couldn't load the picture (${res.status})`);
	return URL.createObjectURL(await res.blob());
}

/** What an organiser can change about an event. */
export type DetailsChanges = Partial<
	Pick<
		EventDetails,
		'title' | 'description' | 'date' | 'endDate' | 'location' | 'icon' | 'maxParticipants'
	>
>;

/** What to say when a participant limit typed in a form isn't valid. */
export const LIMIT_ERROR = 'The participant limit must be a whole number of at least 1.';

/**
 * A participant limit typed in a form: null when it's empty (no limit),
 * undefined when it isn't a whole number of at least 1.
 */
export function parseLimit(text: string): number | null | undefined {
	const t = text.trim();
	if (!t) return null;
	const n = Number(t);
	return Number.isInteger(n) && n >= 1 ? n : undefined;
}

/**
 * The end time once the start moves without a new end: moved along with it,
 * so the event lasts as long as before. Null when the start is cleared or
 * there was no start to measure from.
 */
function movedEnd(current: EventContent, changes: DetailsChanges): string | null {
	if (!('date' in changes) || 'endDate' in changes) return current.endDate ?? null;
	const start = Date.parse(current.date ?? '');
	const end = Date.parse(current.endDate ?? '');
	const next = Date.parse(changes.date ?? '');
	if ([start, end, next].some(Number.isNaN)) return null;
	return new Date(next + (end - start)).toISOString();
}

/**
 * Changes the event's details. Setting, moving or clearing the date or place
 * raises the version, so earlier answers show as given before the plan changed.
 * The title and description are the room's name and topic, which other Matrix
 * apps show too.
 */
export async function updateDetails(roomId: string, changes: DetailsChanges): Promise<void> {
	const client = getClient();
	const { title, description, ...rest } = changes;
	// Before the change message, so one that fails to send doesn't stop them
	// being saved. One at a time: sent together, the room sometimes kept the old name.
	if (title !== undefined) await whenAllowed(() => client.setRoomName(roomId, title));
	if (description !== undefined) await whenAllowed(() => client.setRoomTopic(roomId, description));
	if (Object.keys(rest).length > 0) {
		// Read from the server: right after joining, the room's state may not have synced yet.
		const current = (await client.getStateEvent(roomId, HYGGR_EVENT, '')) as EventContent;
		// The new date and place, if they changed.
		const change: EventChange = {};
		for (const k of ['date', 'location'] as const) {
			if (k in rest && (rest[k] ?? null) !== (current[k] ?? null)) change[k] = rest[k] ?? null;
		}
		const moved = Object.keys(change).length > 0;
		await whenAllowed(() =>
			client.sendStateEvent(roomId, HYGGR_EVENT, {
				...current,
				endDate: movedEnd(current, rest),
				...rest,
				version: (current.version ?? 0) + (moved ? 1 : 0)
			})
		);
		if (moved) await whenAllowed(() => announceChange(client, roomId, change));
	}
}

/**
 * Sends, waiting and trying again while Synapse says to slow down: saving the
 * details a few times in a row runs into its limit on events per user.
 */
async function whenAllowed<T>(send: () => Promise<T>): Promise<T> {
	for (let waited = 0; ;) {
		try {
			return await send();
		} catch (e) {
			if (!(e instanceof MatrixError && e.isRateLimitError())) throw e;
			const wait = e.getRetryAfterMs() ?? 1000;
			if (waited + wait > 30_000) throw e;
			waited += wait;
			await new Promise((resolve) => setTimeout(resolve, wait));
		}
	}
}
