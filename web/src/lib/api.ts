// Calls to our Go server. Every route lives under /api.

import type { EventDetails } from './matrix.svelte.ts';

// accessToken is the caller's Matrix access token, for routes that act as them.
async function request<T>(
	method: string,
	path: string,
	{ body, accessToken }: { body?: unknown; accessToken?: string } = {}
): Promise<T> {
	const headers: Record<string, string> = {};
	if (body !== undefined) headers['Content-Type'] = 'application/json';
	if (accessToken) headers.Authorization = `Bearer ${accessToken}`;
	const res = await fetch(`/api${path}`, {
		method,
		headers,
		body: body === undefined ? undefined : JSON.stringify(body)
	});
	// Empty for 204, and maybe not JSON when a proxy answers instead of our server.
	const resBody = res.status === 204 ? undefined : await res.json().catch(() => undefined);
	if (!res.ok) {
		const message = typeof resBody?.error === 'string' ? resBody.error : null;
		throw new ApiError(message ?? `Request failed (${res.status})`, res.status, message !== null);
	}
	return resBody as T;
}

/** An error response from our server, with its HTTP status. */
export class ApiError extends Error {
	constructor(
		message: string,
		readonly status: number,
		/** Whether our server wrote the message, for users, rather than e.g. a proxy answering for it. */
		readonly fromServer = false
	) {
		super(message);
	}
}

const get = <T>(path: string, accessToken?: string) => request<T>('GET', path, { accessToken });
const post = <T>(path: string, body: unknown, accessToken?: string) =>
	request<T>('POST', path, { body, accessToken });
const del = (path: string, accessToken: string) => request<void>('DELETE', path, { accessToken });

export interface InstanceConfig {
	serverName: string;
	publicUrl: string;
}

export interface Root {
	res: string;
}

/** The event an invite link leads to. */
export interface Invite {
	roomId: string;
	details: EventDetails;
	/** The organiser's name in the event, or "" if unknown. */
	organizerName: string;
	/** Whether /api/invites/{token}/picture has a picture. */
	hasPicture: boolean;
	/** The event has reached its participant limit, so nobody new can join. */
	full: boolean;
}

/** A new event's room and its organiser, who is invited to it. */
export interface CreatedEvent {
	userId: string;
	roomId: string;
	/** Link others can join the event with. Missing if the server couldn't save it. */
	inviteLink?: string;
}

/** The event an account on another homeserver was invited to. */
export interface OpenIdJoin {
	roomId: string;
	/** Our server name, for the other homeserver to join the room through. */
	serverName: string;
}

/** An event's invite link. */
export interface RoomInvite {
	inviteLink: string;
}

/** A login for a Matrix user the server just created. */
export interface CreatedUser {
	userId: string;
	accessToken: string;
	deviceId: string;
}

/** A name on an event's participant list and its guest account's user ID. */
export interface Participant {
	name: string;
	userId: string;
}

/** The login for a name on the participant list, and the event's room. */
export interface GuestLogin {
	roomId: string;
	userId: string;
	accessToken: string;
	deviceId: string;
}

export interface Event {
	title: string;
	description?: string;
	/** ISO 8601, or null while not decided. */
	date?: string | null;
	location?: string | null;
	encrypted: boolean;
}

export const api = {
	config: () => get<InstanceConfig>('/config'),
	root: () => get<Root>('/'),
	/** Creates a Matrix user with a password. displayName defaults to the username. */
	createUser: (user: { username: string; password: string; displayName?: string }) =>
		post<CreatedUser>('/users', user),
	/** Gives the guest account accessToken belongs to a password, so it's a normal account. */
	upgradeGuest: (password: string, accessToken: string) =>
		post<void>('/users/upgrade', { password }, accessToken),
	/**
	 * Creates an event, organised by the account accessToken belongs to. Only
	 * accounts with a password may: not guests on a participant list.
	 */
	createEvent: (event: Event, accessToken: string) =>
		post<CreatedEvent>('/events', event, accessToken),
	/** Deletes an event for everyone. Only the organiser who created it may. */
	deleteEvent: (roomId: string, accessToken: string) =>
		del(`/events/${encodeURIComponent(roomId)}`, accessToken),
	/** Looks up the room an invite link's token leads to. */
	lookupInvite: (token: string) => get<Invite>(`/invites/${encodeURIComponent(token)}`),
	/**
	 * Has the bot invite the account accessToken belongs to into the event an
	 * invite link leads to, so it can join with its own account.
	 */
	joinInvite: (token: string, accessToken: string) =>
		post<{ roomId: string }>(`/invites/${encodeURIComponent(token)}/join`, undefined, accessToken),
	/**
	 * Has the bot invite an account on another homeserver into the event an
	 * invite link leads to. The account proves who it is with an OpenID token
	 * from its homeserver, which our server checks with that homeserver.
	 */
	joinWithOpenId: (token: string, openIdToken: string, serverName: string) =>
		post<OpenIdJoin>(`/invites/${encodeURIComponent(token)}/join/openid`, {
			openIdToken,
			serverName
		}),
	/** Gets an event's invite link from the server. Only people in the event's room may. */
	roomInvite: (roomId: string, accessToken: string) =>
		get<RoomInvite>(`/events/${encodeURIComponent(roomId)}/invite`, accessToken),
	/** Takes someone out of an event. accessToken is an organiser's. */
	removeParticipant: (roomId: string, userId: string, accessToken: string) =>
		del(
			`/events/${encodeURIComponent(roomId)}/participants/${encodeURIComponent(userId)}`,
			accessToken
		),
	/** Gets an event's participant list, without logins. Only people in the event's room may. */
	listGuests: (roomId: string, accessToken: string) =>
		get<{ guests: Participant[] }>(`/events/${encodeURIComponent(roomId)}/guests`, accessToken),
	/** The participant list of the event an invite link leads to, without logins. */
	inviteGuests: (token: string) =>
		get<{ guests: Participant[] }>(`/invites/${encodeURIComponent(token)}/guests`),
	/** A new login for the name you picked from the list. The guest is invited to the room. */
	joinAsGuest: (token: string, userId: string) =>
		post<GuestLogin>(`/invites/${encodeURIComponent(token)}/guests/join`, { userId }),
	/**
	 * Claims a name on the participant list for the account accessToken belongs
	 * to, which is then invited to the event, so it joins with its own account.
	 */
	claimGuest: (token: string, userId: string, accessToken: string) =>
		post<{ roomId: string; name: string }>(
			`/invites/${encodeURIComponent(token)}/guests/claim`,
			{ userId },
			accessToken
		),
	/**
	 * Puts the name you typed on the participant list of the event an invite link
	 * leads to, and gives a login for it, as joinAsGuest does.
	 */
	joinAsNewGuest: (token: string, name: string) =>
		post<GuestLogin>(`/invites/${encodeURIComponent(token)}/guests`, { name })
};
