// Your Matrix account's settings: profile picture and email addresses, and
// turning a guest account into a normal one. Your name is changed with setMyName
// in eventRoom.svelte.ts. Everything but the guest upgrade goes straight to
// Synapse.

import { MatrixError, type IAddThreePidOnlyBody } from 'matrix-js-sdk';
import { api } from './api.ts';
import { getClient, matrix, takeOverEncryptionKeys } from './matrix.svelte.ts';
import { saveSession, session } from './session.svelte.ts';

const MIN_PASSWORD_LENGTH = 8;

/** The username you sign in with: your Matrix ID without the @ and server. */
export function username(userId: string): string {
	return userId.replace(/^@/, '').split(':')[0];
}

/**
 * Turns your guest account into one you sign in to with your username and this
 * password. You stay signed in here; other devices signed in as you are signed
 * out.
 */
export async function upgradeGuest(password: string): Promise<void> {
	const s = session.matrix;
	if (!s) throw new Error('Not signed in');
	// Counted in characters, as the server does, not UTF-16 units.
	if ([...password].length < MIN_PASSWORD_LENGTH)
		throw new Error(`The password must be at least ${MIN_PASSWORD_LENGTH} characters.`);
	await api.upgradeGuest(password, s.accessToken);
	saveSession({ ...s, hasPassword: true });
	// The upgrade worked even if this fails; encrypted history is what's at stake.
	await takeOverEncryptionKeys(password).catch((e) =>
		console.warn('Could not take over the encryption keys', e)
	);
}

const MAX_PICTURE_BYTES = 10 * 1024 * 1024;

/** Uploads a picture and makes it your profile picture in all your events. */
export async function setAvatar(file: File): Promise<void> {
	if (!file.type.startsWith('image/')) throw new Error('Choose an image file.');
	if (file.size > MAX_PICTURE_BYTES) throw new Error('The picture can be at most 10 MB.');
	const client = getClient();
	const { content_uri } = await client.uploadContent(file, { type: file.type });
	await client.setAvatarUrl(content_uri);
	matrix.avatarUrl = content_uri;
}

/** Removes your profile picture, so your initial is shown instead. */
export async function removeAvatar(): Promise<void> {
	await getClient().setAvatarUrl('');
	matrix.avatarUrl = '';
}

/** The email addresses on your account. */
export async function listEmails(): Promise<string[]> {
	const { threepids } = await getClient().getThreePids();
	return threepids.filter((t) => t.medium === 'email').map((t) => t.address);
}

/** An email address waiting for you to open the link Synapse sent to it. */
export interface PendingEmail {
	address: string;
	sid: string;
	clientSecret: string;
}

/**
 * Asks Synapse to send a confirmation link to an address. Once it's opened,
 * finish with confirmEmail.
 */
export async function requestEmail(address: string): Promise<PendingEmail> {
	const email = address.trim();
	if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) throw new Error("That email doesn't look right.");
	const client = getClient();
	const clientSecret = client.generateClientSecret();
	try {
		const { sid } = await client.requestAdd3pidEmailToken(email, clientSecret, 1);
		return { address: email, sid, clientSecret };
	} catch (e) {
		if (e instanceof MatrixError && e.errcode === 'M_THREEPID_IN_USE')
			throw new Error('That email is already used by another account.');
		throw e;
	}
}

/**
 * Adds a confirmed address to your account. Synapse asks for your password
 * again before changing how the account can be recovered.
 */
export async function confirmEmail(pending: PendingEmail, password: string): Promise<void> {
	const client = getClient();
	const body: IAddThreePidOnlyBody = { sid: pending.sid, client_secret: pending.clientSecret };
	try {
		try {
			await client.addThreePidOnly(body);
			return;
		} catch (e) {
			// 401 with a session: Synapse wants us to prove who we are.
			const session = e instanceof MatrixError ? e.data.session : undefined;
			if (!(e instanceof MatrixError) || e.httpStatus !== 401 || typeof session !== 'string')
				throw e;
			body.auth = {
				type: 'm.login.password',
				session,
				identifier: { type: 'm.id.user', user: client.getSafeUserId() },
				password
			} as IAddThreePidOnlyBody['auth'];
		}
		await client.addThreePidOnly(body);
	} catch (e) {
		if (e instanceof MatrixError) {
			if (e.errcode === 'M_FORBIDDEN') throw new Error('Wrong password.');
			if (e.errcode === 'M_THREEPID_AUTH_FAILED')
				throw new Error("The link hasn't been opened yet. Check your inbox.");
			if (e.errcode === 'M_THREEPID_IN_USE')
				throw new Error('That email is already used by another account.');
		}
		throw e;
	}
}

/** Removes an email address from your account. */
export async function removeEmail(address: string): Promise<void> {
	await getClient().deleteThreePid('email', address);
}
