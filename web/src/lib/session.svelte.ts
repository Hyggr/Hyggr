// Who is logged in.
//
// `matrix` is the Matrix login the web app uses to talk to Synapse. It is kept in
// localStorage, so a page reload keeps you signed in. Clearing the site's data
// loses it, and for a name-only account (no password) that loses the account.
//
// `user` is the account in our own server's user table (Register page). It is kept
// in memory only.

import type { User } from './api.ts';

export interface MatrixSession {
	userId: string;
	accessToken: string;
	deviceId: string;
	/** True when the account has a password, so the user can sign in again later. */
	hasPassword: boolean;
}

const KEY = 'hyggr.session';

export const session = $state<{ user: User | null; matrix: MatrixSession | null }>({
	user: null,
	matrix: loadSession()
});

function loadSession(): MatrixSession | null {
	try {
		const raw = localStorage.getItem(KEY);
		if (!raw) return null;
		const s = JSON.parse(raw) as Partial<MatrixSession>;
		if (typeof s.userId !== 'string' || typeof s.accessToken !== 'string') return null;
		if (typeof s.deviceId !== 'string') return null;
		return {
			userId: s.userId,
			accessToken: s.accessToken,
			deviceId: s.deviceId,
			hasPassword: !!s.hasPassword
		};
	} catch {
		return null;
	}
}

export function saveSession(s: MatrixSession) {
	session.matrix = s;
	try {
		localStorage.setItem(KEY, JSON.stringify(s));
	} catch {
		// Storage is blocked: the session lasts until the page is reloaded.
	}
}

export function clearSession() {
	session.matrix = null;
	try {
		localStorage.removeItem(KEY);
	} catch {
		// Nothing stored.
	}
}
