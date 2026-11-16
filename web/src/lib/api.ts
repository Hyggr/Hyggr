// Calls to our Go server. Every route lives under /api.

async function get<T>(path: string): Promise<T> {
	const res = await fetch(`/api${path}`);
	const body = await res.json();
	if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`);
	return body as T;
}

async function post<T>(path: string, body: unknown): Promise<T> {
	const res = await fetch(`/api${path}`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	});
	const resBody = await res.json();
	if (!res.ok) throw new Error(resBody.error ?? `Request failed (${res.status})`);
	return resBody as T;
}

export interface InstanceConfig {
	serverName: string;
	publicUrl: string;
}

export interface Root {
	res: string;
}

export interface User {
	id: number;
	username: string;
	displayName: string;
	createdAt: string;
}

/** A new event: a Matrix login for the organiser, who is invited to the event's room. */
export interface CreatedEvent {
	userId: string;
	accessToken: string;
	deviceId: string;
	roomId: string;
}

export const api = {
	config: () => get<InstanceConfig>('/config'),
	root: () => get<Root>('/'),
	user: (username: string) => get<User>(`/users/${encodeURIComponent(username)}`),
	createUser: (user: { username: string; displayName: string }) => post<User>('/users', user),
	createEvent: (event: { title: string; displayName: string; encrypted: boolean }) =>
		post<CreatedEvent>('/events', event)
};
