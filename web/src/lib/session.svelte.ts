// Who is logged in.
//
// `matrix` is the Matrix login the web app uses to talk to Synapse. It is kept in
// localStorage, so a page reload keeps you signed in. Clearing the site's data
// signs you out: with your password, or for a guest by picking your name from
// the event's invite link again.

export interface MatrixSession {
	userId: string;
	accessToken: string;
	deviceId: string;
	/**
	 * True for an account with a password. False for a guest on an event's
	 * participant list, who signs in through the invite link and can't organise.
	 */
	hasPassword: boolean;
}

const KEY = 'hyggr.session';

export const session = $state<{ matrix: MatrixSession | null }>({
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
