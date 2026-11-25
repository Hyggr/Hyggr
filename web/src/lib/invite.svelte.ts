// An event's details and picture for its invitation page, read once from the
// Hyggr server. Unlike openEventRoom it doesn't follow the room, and it works
// before you've joined or signed in: call it again to get fresh details.

import { api, type Participant } from './api.ts';
import { joinEvent, start, type EventDetails } from './matrix.svelte.ts';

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
	const login = await api.joinAsGuest(token, userId);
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
