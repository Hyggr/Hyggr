// An event's details and picture for its invitation page, read once from the
// Hyggr server. Unlike openEventRoom it doesn't follow the room, and it works
// before you've joined or signed in: call it again to get fresh details.

import { api, ApiError, type GuestLogin, type Participant } from './api.ts';
import {
	joinedRooms,
	joinEvent,
	joinEventAs,
	shownTitle,
	start,
	type EventDetails
} from './matrix.svelte.ts';
import { session } from './session.svelte.ts';
import { UserError } from './errors.ts';

export interface EventInvitation {
	roomId: string;
	details: EventDetails;
	/** The organiser's name, or "" if unknown. */
	organizerName: string;
	/** The event's picture as a URL an <img> can show, or null if it has none. */
	picture: string | null;
	/** The event has reached its participant limit. */
	full: boolean;
}

/** Loads the event an invite link's token leads to. Throws if the link isn't valid. */
export async function loadInvite(token: string): Promise<EventInvitation> {
	const invite = await api.lookupInvite(token);
	return {
		roomId: invite.roomId,
		// Only shown, never edited, so the stand-in title can go in here.
		details: { ...invite.details, title: shownTitle(invite.details.title) },
		organizerName: invite.organizerName,
		full: invite.full,
		// Served by our server, so it needs no sign-in. The time stops the browser
		// showing an old picture after the organiser changes it.
		picture: invite.hasPicture
			? `/api/invites/${encodeURIComponent(token)}/picture?t=${Date.now()}`
			: null
	};
}

/**
 * Joins the event an invite link leads to with the account signed in on this
 * device: the server invites it to the room first. Returns the event's room ID,
 * or null when that account can't join this way, so the visitor should pick
 * their name from the participant list, or add it, instead: nobody is signed
 * in, the sign-in was refused, or it's a guest of another event.
 */
export async function joinAsYourself(token: string): Promise<string | null> {
	if (!session.matrix) return null;
	const res = await api.joinInvite(token, session.matrix.accessToken).catch((e) => {
		if (e instanceof ApiError && (e.status === 401 || e.status === 403)) return null;
		throw e;
	});
	if (!res) return null;
	await joinEvent(res.roomId);
	return res.roomId;
}

/**
 * Claims the name picked from the participant list for the account signed in
 * on this device: joins the event with that account, which goes by the name in
 * it. Returns the room ID.
 */
export async function claimName(token: string, userId: string): Promise<string> {
	if (!session.matrix) throw new UserError('Sign in to join with your account.');
	const { roomId, name } = await api.claimGuest(token, userId, session.matrix.accessToken);
	await joinEventAs(roomId, name);
	return roomId;
}

/**
 * Whether the account signed in on this device has joined the event already.
 * False when that can't be found out, e.g. the sign-in was refused.
 */
export async function isInEvent(roomId: string): Promise<boolean> {
	return (await joinedRooms().catch((): string[] => [])).includes(roomId);
}

/** The names on the participant list of the event an invite link leads to. */
export async function loadGuests(token: string): Promise<Participant[]> {
	return (await api.inviteGuests(token)).guests;
}

/**
 * Signs in on this device as the name picked from the participant list, and
 * joins the event. Whoever was signed in here before is signed out. Returns the
 * event's room ID.
 */
export async function joinAsGuest(token: string, userId: string): Promise<string> {
	return signInAndJoin(await api.joinAsGuest(token, userId));
}

/**
 * Puts the name typed by someone who isn't on the participant list on it, then
 * signs in and joins as that name, like joinAsGuest. Returns the room ID.
 */
export async function joinAsNewGuest(token: string, name: string): Promise<string> {
	return signInAndJoin(await api.joinAsNewGuest(token, name));
}

async function signInAndJoin(login: GuestLogin): Promise<string> {
	// The guest has no password: the link is how it signs in again.
	await start({
		userId: login.userId,
		accessToken: login.accessToken,
		deviceId: login.deviceId,
		hasPassword: false
	});
	await joinEvent(login.roomId);
	return login.roomId;
}
