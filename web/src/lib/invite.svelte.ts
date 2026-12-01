// An event's details and picture for its invitation page, read once from the
// Hyggr server. Unlike openEventRoom it doesn't follow the room, and it works
// before you've joined or signed in: call it again to get fresh details.

import { api, type GuestLogin, type Participant } from './api.ts';
import { MatrixError } from 'matrix-js-sdk';
import { getClient, joinEvent, start, type EventDetails } from './matrix.svelte.ts';
import { session } from './session.svelte.ts';

export interface EventInvitation {
	roomId: string;
	details: EventDetails;
	/** The organiser's name, or "" if unknown. */
	organizerName: string;
	/** The event's picture as a URL an <img> can show, or null if it has none. */
	picture: string | null;
}

/** Loads the event an invite link's token leads to. Throws if the link isn't valid. */
export async function loadInvite(token: string): Promise<EventInvitation> {
	const invite = await api.lookupInvite(token);
	return {
		roomId: invite.roomId,
		details: invite.details,
		organizerName: invite.organizerName,
		// Served by our server, so it needs no sign-in. The time stops the browser
		// showing an old picture after the organiser changes it.
		picture: invite.hasPicture
			? `/api/invites/${encodeURIComponent(token)}/picture?t=${Date.now()}`
			: null
	};
}

/**
 * Joins the event with the account already signed in on this device, if it may:
 * the organiser (invited when they created it) and anyone already in it. Returns
 * false when nobody is signed in or the account isn't let in, so the visitor
 * should pick their name from the participant list, or add it, instead.
 */
export async function joinAsYourself(roomId: string): Promise<boolean> {
	if (!session.matrix) return false;
	try {
		// Joining a room you're already in just succeeds again.
		await joinEvent(roomId);
		return true;
	} catch (e) {
		// Not invited: the room is invite-only.
		if (e instanceof MatrixError && e.errcode === 'M_FORBIDDEN') return false;
		// No client running, e.g. the saved session was refused.
		if (!isRunning()) return false;
		throw e;
	}
}

function isRunning(): boolean {
	try {
		getClient();
		return true;
	} catch {
		return false;
	}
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
