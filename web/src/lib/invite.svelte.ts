// An event's details and picture for its invitation page, read once from the
// Hyggr server. Unlike openEventRoom it doesn't follow the room, and it works
// before you've joined or signed in: call it again to get fresh details.

import { api } from './api.ts';
import type { EventDetails } from './matrix.svelte.ts';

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
