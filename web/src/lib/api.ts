// Calls to our Go server. Every route lives under /api.

import type { EventDetails } from './matrix.svelte.ts';

// accessToken is the caller's Matrix access token, for routes that act as them.
async function get<T>(path: string, accessToken?: string): Promise<T> {
	const headers: Record<string, string> = {};
	if (accessToken) headers.Authorization = `Bearer ${accessToken}`;
	const res = await fetch(`/api${path}`, { headers });
	const body = await res.json();
	if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`);
	return body as T;
}

async function post<T>(path: string, body: unknown, accessToken?: string): Promise<T> {
	const headers: Record<string, string> = { 'Content-Type': 'application/json' };
	if (accessToken) headers.Authorization = `Bearer ${accessToken}`;
	const res = await fetch(`/api${path}`, {
		method: 'POST',
		headers,
		body: JSON.stringify(body)
	});
	const resBody = await res.json();
	if (!res.ok) throw new Error(resBody.error ?? `Request failed (${res.status})`);
	return resBody as T;
}

async function del(path: string, accessToken: string): Promise<void> {
	const res = await fetch(`/api${path}`, {
		method: 'DELETE',
		headers: { Authorization: `Bearer ${accessToken}` }
	});
	if (res.ok) return;
	const body = await res.json().catch(() => ({}));
	throw new Error(body.error ?? `Request failed (${res.status})`);
}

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
}

/** A new event's room and its organiser, who is invited to it. */
export interface CreatedEvent {
	userId: string;
	roomId: string;
	/** Link others can join the event with. Missing if the server couldn't save it. */
	inviteLink?: string;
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

/** The login for a name picked from the participant list, and the event's room. */
export interface GuestLogin {
	roomId: string;
	userId: string;
	accessToken: string;
	deviceId: string;
}

export interface Event {
	title: string;
	description?: string;
	encrypted: boolean;
}

export const api = {
	config: () => get<InstanceConfig>('/config'),
	root: () => get<Root>('/'),
	/** Creates a Matrix user with a password. displayName defaults to the username. */
	createUser: (user: { username: string; password: string; displayName?: string }) =>
		post<CreatedUser>('/users', user),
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
	/** Gets an event's invite link from the server. Only people in the event's room may. */
	roomInvite: (roomId: string, accessToken: string) =>
		get<RoomInvite>(`/events/${encodeURIComponent(roomId)}/invite`, accessToken),
	/**
	 * Puts a name on an event's participant list; the server makes its account.
	 * accessToken is the organiser's.
	 */
	addGuest: (roomId: string, name: string, accessToken: string) =>
		post<Participant>(`/events/${encodeURIComponent(roomId)}/guests`, { name }, accessToken),
	/** Gets an event's participant list, without logins. Only people in the event's room may. */
	listGuests: (roomId: string, accessToken: string) =>
		get<{ guests: Participant[] }>(`/events/${encodeURIComponent(roomId)}/guests`, accessToken),
	/** The participant list of the event an invite link leads to, without logins. */
	inviteGuests: (token: string) =>
		get<{ guests: Participant[] }>(`/invites/${encodeURIComponent(token)}/guests`),
	/** A new login for the name you picked from the list. The guest is invited to the room. */
	joinAsGuest: (token: string, userId: string) =>
		post<GuestLogin>(`/invites/${encodeURIComponent(token)}/guests/join`, { userId })
};
