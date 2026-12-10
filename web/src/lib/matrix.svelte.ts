// The web app's Matrix client. After signing in, the browser talks to Synapse
// directly (report §7); our Go server only creates accounts and event rooms.
//
// Only Hyggr rooms are shown: rooms with a "hyggr.event" state event. A Matrix
// account can also be in other rooms (chats from Element and so on). Their
// content is never shown, and after the first sync they are left out of later
// syncs as well.

import {
	ClientEvent,
	ContentHelpers,
	EventType,
	createClient,
	EventStatus,
	Filter,
	M_POLL_START,
	MatrixError,
	PendingEventOrdering,
	RelationType,
	RoomEvent,
	RoomStateEvent,
	SyncState,
	type AuthDict,
	type MatrixClient,
	type Room
} from 'matrix-js-sdk';
import type { MRoomTopicEventContent } from 'matrix-js-sdk/lib/@types/topic';
import { api } from './api.ts';
import { clearSession, saveSession, session, type MatrixSession } from './session.svelte.ts';
import {
	checkThisDevice,
	listenForVerification,
	resetVerification
} from './verification.svelte.ts';
import { SIGNED_OUT, UserError } from './errors.ts';
import { checkRecovery, resetRecovery, secretStorageCallbacks } from './recovery.svelte.ts';
import { forgetPushSubscription } from './push.svelte.ts';
import { EVENT_CHANGE } from './eventChange.ts';
/** The state event that makes a room a Hyggr event. Matches server/internal/matrix/rooms.go. */
export const HYGGR_EVENT = 'hyggr.event';

/**
 * The content of a room's "hyggr.event" state event: what Matrix has no standard
 * event for. The title and description are the room's name and topic.
 */
export interface EventContent {
	date: string | null;
	endDate: string | null;
	location: string | null;
	finalized: boolean;
	version: number;
	organizer: string;
	/** A predefined icon (lib/eventIcons.ts), shown when there's no picture. */
	icon?: string;
	/** How many may take part, apart from those who can't go. No limit when missing or null. */
	maxParticipants?: number | null;
}

/** An event's details: its "hyggr.event" content, and the room's name and topic. */
export interface EventDetails extends EventContent {
	/** The room's name, or '' if it has none: show it with shownTitle. */
	title: string;
	description: string;
}

/** An event's title as shown, with a stand-in for a room without a name, e.g. one cleared in another Matrix app. */
export const shownTitle = (title: string) => title || 'Untitled event';

/** One event in the lists on the home page. */
export interface EventSummary {
	roomId: string;
	title: string;
	date: string | null;
	location: string | null;
	picture: string | null;
	icon: string | null;
}

export const matrix = $state<{
	/** signedOut: no session. starting: first sync running. offline: lost the connection, retrying. */
	status: 'signedOut' | 'starting' | 'ready' | 'offline';
	/** Your display name on Matrix, once loaded. */
	displayName: string;
	/** Your profile picture as an mxc:// URL, or '' for none. */
	avatarUrl: string;
	/** Events you have joined, soonest first. */
	events: EventSummary[];
	/** Events you are invited to but haven't joined yet. */
	invites: EventSummary[];
}>({ status: 'signedOut', displayName: '', avatarUrl: '', events: [], invites: [] });

// Synapse is reached through the address the page came from: Vite forwards
// /_matrix in development, Caddy in production.
const homeserverUrl = window.location.origin;

let client: MatrixClient | null = null;

/** The running client. Throws when nobody is signed in. */
export function getClient(): MatrixClient {
	if (!client) throw new UserError(SIGNED_OUT);
	return client;
}

// Each device gets its own crypto database, so a store left behind by another
// account or device can never be opened by mistake.
function cryptoPrefix(s: MatrixSession): string {
	return `hyggr:${s.userId}:${s.deviceId}`;
}

/** A client for what needs no account, e.g. signing in. */
export function signedOutClient(): MatrixClient {
	return createClient({ baseUrl: homeserverUrl });
}

/**
 * Signs in with a username (or full Matrix ID) or an email address on the
 * account, and the password, then starts syncing.
 */
export async function login(usernameOrEmail: string, password: string): Promise<void> {
	// A Matrix ID starts with @; an email has it later.
	const email = usernameOrEmail.indexOf('@') > 0;
	const res = await signedOutClient().loginRequest({
		type: 'm.login.password',
		identifier: email
			? { type: 'm.id.thirdparty', medium: 'email', address: usernameOrEmail }
			: { type: 'm.id.user', user: usernameOrEmail },
		password,
		initial_device_display_name: 'Hyggr web'
	});
	await start({
		userId: res.user_id,
		accessToken: res.access_token,
		deviceId: res.device_id,
		hasPassword: true
	});
}

/**
 * Creates a Matrix account with a password and signs in to it. Synapse doesn't
 * allow sign-up directly, so our Go server creates the account.
 */
export async function register(
	username: string,
	password: string,
	displayName: string
): Promise<void> {
	const res = await api.createUser({ username, password, displayName });
	await start({ ...res, hasPassword: true });
}

/**
 * With pending events detached (see startClient below), a failed send holds
 * back every later one in its room until it's resent. Only chat messages and
 * polls have a retry button, so any other failed send, e.g. a vote, an edit or
 * a change message, is dropped. Whatever sent it still gets the error.
 */
function dropFailedSendsWithoutRetry(c: MatrixClient) {
	c.on(RoomEvent.LocalEchoUpdated, (ev) => {
		if (ev.status !== EventStatus.NOT_SENT) return;
		const type = ev.getType();
		const hasRetry =
			((type === EventType.RoomMessage && ev.getContent().msgtype !== EVENT_CHANGE) ||
				M_POLL_START.matches(type)) &&
			!ev.isRelation(RelationType.Replace);
		if (hasRetry) return;
		// Not while the SDK is still announcing the failure.
		queueMicrotask(() => {
			if (ev.status === EventStatus.NOT_SENT) c.cancelPendingEvent(ev);
		});
	});
}

/** Starts syncing with the session kept from an earlier visit, if there is one. */
export async function resume(): Promise<void> {
	if (session.matrix) await start(session.matrix);
}

/**
 * Starts the client with a session, saves the session, and resolves once the
 * first sync is done. Rejects (and forgets the session) if Synapse refuses the
 * access token. Losing the connection is not an error: the client keeps
 * retrying, with matrix.status "offline" meanwhile.
 */
export async function start(s: MatrixSession): Promise<void> {
	stop();
	// The previous account isn't signed out, so its pusher would keep sending
	// its notifications to this browser.
	if (session.matrix && session.matrix.userId !== s.userId) {
		await forgetPushSubscription().catch(() => {});
	}
	saveSession(s);
	matrix.status = 'starting';

	const c = createClient({
		baseUrl: homeserverUrl,
		userId: s.userId,
		accessToken: s.accessToken,
		deviceId: s.deviceId,
		timelineSupport: true,
		// Hands the SDK the recovery key while one is being saved or entered.
		cryptoCallbacks: secretStorageCallbacks
	});
	client = c;
	dropFailedSendsWithoutRetry(c);
	c.getProfileInfo(s.userId)
		.then((p) => {
			if (client !== c) return;
			matrix.displayName = p.displayname ?? '';
			matrix.avatarUrl = p.avatar_url ?? '';
		})
		.catch(() => {});
	c.on(ClientEvent.Room, refresh);
	c.on(RoomEvent.MyMembership, refresh);
	c.on(RoomStateEvent.Events, refresh);

	const firstSync = new Promise<void>((resolve, reject) => {
		c.on(ClientEvent.Sync, (state, _prev, data) => {
			if (client !== c) return;
			if (state === SyncState.Prepared || state === SyncState.Syncing) {
				if (matrix.status !== 'starting') matrix.status = 'ready';
				resolve();
			} else if (state === SyncState.Error || state === SyncState.Reconnecting) {
				if (data?.error instanceof MatrixError && data.error.errcode === 'M_UNKNOWN_TOKEN') {
					reject(new UserError('Your sign-in has expired. Sign in again.'));
				} else {
					matrix.status = 'offline';
				}
			}
		});
	});
	// End-to-end encryption. Keys are kept in IndexedDB, per device.
	await c.initRustCrypto({ cryptoDatabasePrefix: cryptoPrefix(s) });
	if (client !== c) return; // stop() was called while waiting
	listenForVerification(c);

	await c.startClient({
		filter: syncFilter(s.userId),
		lazyLoadMembers: true,
		// Messages still being sent are kept apart from the timeline, and each
		// joins it where the server put it. Otherwise one held back (e.g. rate
		// limited) stays ahead of messages others sent in the meantime.
		pendingEventOrdering: PendingEventOrdering.Detached
	});
	try {
		await firstSync;
	} catch (e) {
		stop();
		await c.clearStores({ cryptoDatabasePrefix: cryptoPrefix(s) }).catch(() => {});
		clearSession();
		throw e;
	}
	if (client !== c) return;
	rememberOtherRooms(c);
	refresh();
	matrix.status = 'ready';
	// In the background: the app works without it, it's retried on the next start.
	setUpCrossSigning(c)
		.then(() => setUpKeyBackup(c))
		.then(() => checkThisDevice(c))
		.then(() => checkRecovery(c))
		.catch((e) => console.warn('Could not set up encryption keys', e));
}

/**
 * Gives a new account its cross-signing keys: the account's own keys, which
 * sign each of its devices, so others can tell its real devices from one the
 * server might add. The first upload needs no password (MSC3967), so guests,
 * who never see their password, get them too.
 *
 * An account that already has the keys is left alone, even when this device
 * doesn't have them (a new device): making new ones would replace the account's
 * identity and untrust its other devices. Such a device has to be verified or
 * restored from the key backup instead.
 */
async function setUpCrossSigning(c: MatrixClient): Promise<void> {
	const crypto = c.getCrypto();
	if (!crypto || (await crypto.isCrossSigningReady())) return;
	if (await crypto.userHasCrossSigningKeys(c.getSafeUserId(), true)) return;
	if (client !== c) return;
	await crypto.bootstrapCrossSigning({
		authUploadDeviceSigningKeys: (makeRequest) => makeRequest(null)
	});
}

/**
 * Sends a request that Synapse may only accept once you've proven who you are:
 * if it answers 401 with a session, the request is sent again with your
 * password.
 */
export async function withPassword<T>(
	password: string,
	request: (auth: AuthDict | null) => Promise<T>
): Promise<T> {
	try {
		return await request(null);
	} catch (e) {
		const session = e instanceof MatrixError ? e.data.session : undefined;
		if (!(e instanceof MatrixError) || e.httpStatus !== 401 || typeof session !== 'string') throw e;
		return await request({
			type: 'm.login.password',
			session,
			identifier: { type: 'm.id.user', user: getClient().getSafeUserId() },
			password
		});
	}
}

/**
 * Makes this device the holder of the account's encryption keys after a guest
 * upgrade, which signs out every other device: if the cross-signing keys were
 * only on one of those, nothing could verify a new device or read the backup.
 * New cross-signing keys replace the old ones, which needs the password, and a
 * new backup replaces the old one. Nothing happens if this device has the keys.
 */
export async function takeOverEncryptionKeys(password: string): Promise<void> {
	const c = getClient();
	const crypto = c.getCrypto();
	if (!crypto || (await crypto.isCrossSigningReady())) return;
	// New keys would be written into an existing recovery key's Secret Storage,
	// which needs that key. Unset it instead: it would only hold the old keys.
	if (await c.secretStorage.hasKey()) await c.secretStorage.setDefaultKeyId(null);
	await crypto.bootstrapCrossSigning({
		setupNewCrossSigning: true,
		authUploadDeviceSigningKeys: async (makeRequest) => {
			await withPassword(password, makeRequest);
		}
	});
	await crypto.resetKeyBackup();
	// A recovery key saved earlier holds the old keys now: offer a new one.
	await checkRecovery(c);
}

/**
 * Turns on the key backup: this decice uploads the keys of the encrypted
 * messages it can read to the homeserver, encrypted with a backup key the
 * server never sees. A new device can download them once it has that key,
 * which it gets by being verified from one of your other devices.
 *
 * Only a device that has the account's cross-signing keys makes a new backup.
 * A new, unverified device must never make on: it would replace backup
 * the account's other devices are using.
 *
 */
async function setUpKeyBackup(c: MatrixClient): Promise<void> {
	const crypto = c.getCrypto();
	if (!crypto) return;

	const backup = await crypto?.getKeyBackupInfo();
	if (client !== c) return; //signed out while waiting

	if (backup) {
		// The account already has one. Use it if this device trusts it.
		await crypto.checkKeyBackupAndEnable();
		return;
	}
	if (!(await crypto.isCrossSigningReady())) return;
	if (client !== c) return;
	await crypto.resetKeyBackup();
}

/** Stops syncing. The session stays saved, so the next page load resumes it. */
export function stop() {
	client?.stopClient();
	client?.removeAllListeners();
	client = null;
	matrix.status = 'signedOut';
	matrix.displayName = '';
	matrix.avatarUrl = '';
	matrix.events = [];
	matrix.invites = [];
	resetVerification();
	resetRecovery();
}

/**
 * Signs out, revoking this device's access token. Every device has its own,
 * also a guest's (each pick from the invite link logs in afresh), so this
 * device's sign-out doesn't affect the others.
 */
export async function signOut(): Promise<void> {
	const c = client;
	const s = session.matrix;

	if (c) {
		try {
			await c.logout(true);
		} catch {
			// Offline, or the token is already gone: forget it anyway.
		}
	}
	stop();
	if (c && s) await c.clearStores({ cryptoDatabasePrefix: cryptoPrefix(s) }).catch(() => {});
	await forgetPushSubscription().catch(() => {});
	clearSession();
}

/**
 * The rooms the signed-in account has joined, asked of Synapse: the synced
 * rooms can be missing one right after the page loads.
 */
export async function joinedRooms(): Promise<string[]> {
	if (!session.matrix) return [];
	const c = createClient({ baseUrl: homeserverUrl, accessToken: session.matrix.accessToken });
	return (await c.getJoinedRooms()).joined_rooms;
}

/**
 * Joins an event room you are invited to, going by `name` in it rather than
 * your profile name. Synapse fills in your picture. Changing your profile name
 * later replaces it.
 */
export async function joinEventAs(roomId: string, name: string): Promise<void> {
	const c = getClient();
	// Sending your own membership as "join" is a join, with the name in it.
	await c.sendStateEvent(
		roomId,
		EventType.RoomMember,
		{ membership: 'join', displayname: name },
		c.getSafeUserId()
	);
}

/** Joins an event room you are invited to. */
export async function joinEvent(roomId: string): Promise<void> {
	await getClient().joinRoom(roomId);
}

/** The room's event details, or null if the room isn't a Hyggr event. */
export function eventDetails(room: Room): EventDetails | null {
	const state = room.currentState;
	const ev = state.getStateEvents(HYGGR_EVENT, '');
	if (!ev) return null;
	// Not room.name: without a name, the SDK makes one up from the members.
	const name = state.getStateEvents(EventType.RoomName, '')?.getContent().name;
	const topic = state.getStateEvents(EventType.RoomTopic, '')?.getContent<MRoomTopicEventContent>();
	return {
		...(ev.getContent() as EventContent),
		title: typeof name === 'string' ? name.trim() : '',
		description: topicText(topic)
	};
}

/** A topic's plain text, or '' if it has none or another app set one this can't read. */
function topicText(content: MRoomTopicEventContent | undefined): string {
	if (!content) return '';
	try {
		const text = ContentHelpers.parseTopicContent(content).text;
		return typeof text === 'string' ? text.trim() : '';
	} catch {
		return '';
	}
}

function summary(room: Room, d: EventDetails): EventSummary {
	return {
		roomId: room.roomId,
		title: shownTitle(d.title),
		date: d.date ?? null,
		location: d.location ?? null,
		picture: room.getMxcAvatarUrl(),
		icon: d.icon ?? null
	};
}

// Rebuilds the event lists from the client's rooms.
function refresh() {
	if (!client) return;
	const events: EventSummary[] = [];
	const invites: EventSummary[] = [];
	for (const room of client.getRooms()) {
		const d = eventDetails(room);
		if (!d) continue;
		const membership = room.getMyMembership();
		if (membership === 'join') events.push(summary(room, d));
		// Invites only carry some of the room's state. Synapse is set to include
		// hyggr.event (room_prejoin_state in synapse/homeserver.yaml).
		else if (membership === 'invite') invites.push(summary(room, d));
	}
	// Events without a date yet go last.
	events.sort((a, b) => (a.date ?? '￿').localeCompare(b.date ?? '￿'));
	matrix.events = events;
	matrix.invites = invites;
}

// Rooms this account has joined that aren't Hyggr events, remembered per
// account so later syncs leave them out. New rooms and invites always come
// through, since they might be events.
const otherRoomsKey = (userId: string) => `hyggr.otherRooms:${userId}`;
const MAX_OTHER_ROOMS = 400;

function loadOtherRooms(userId: string): string[] {
	try {
		const list: unknown = JSON.parse(localStorage.getItem(otherRoomsKey(userId)) ?? '[]');
		if (!Array.isArray(list)) return [];
		return list.filter((id): id is string => typeof id === 'string').slice(0, MAX_OTHER_ROOMS);
	} catch {
		return [];
	}
}

function rememberOtherRooms(c: MatrixClient) {
	const userId = c.getSafeUserId();
	const ids = new Set(loadOtherRooms(userId));
	for (const room of c.getRooms()) {
		if (room.getMyMembership() === 'join' && !eventDetails(room)) ids.add(room.roomId);
	}
	try {
		localStorage.setItem(otherRoomsKey(userId), JSON.stringify([...ids].slice(0, MAX_OTHER_ROOMS)));
	} catch {
		// Storage is blocked: those rooms are synced again next time.
	}
}

// What Synapse sends on each sync: no presence, no rooms known not to be events,
// and only the members who have spoken (the rest load when an event is opened).
function syncFilter(userId: string): Filter {
	const other = loadOtherRooms(userId);
	return Filter.fromJson(userId, '', {
		presence: { not_types: ['*'] },
		room: {
			...(other.length ? { not_rooms: other } : {}),
			timeline: { limit: 20, lazy_load_members: true },
			state: { lazy_load_members: true }
		}
	});
}
