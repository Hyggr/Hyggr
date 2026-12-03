// Your Matrix account's settings: profile picture and email addresses, turning
// a guest account into a normal one, and a new password when you've forgotten
// it. Your name is changed with setMyName in eventRoom.svelte.ts. Everything but
// the guest upgrade goes straight to Synapse.

import {
	ClientEvent,
	MatrixError,
	type IAddThreePidOnlyBody,
	type MatrixEvent
} from 'matrix-js-sdk';
import { api } from './api.ts';
import {
	getClient,
	login,
	matrix,
	signedOutClient,
	takeOverEncryptionKeys,
	withPassword
} from './matrix.svelte.ts';
import { saveSession, session } from './session.svelte.ts';
import { UserError } from './errors.ts';

export const MIN_PASSWORD_LENGTH = 8;
/** The server's limits on a username and a display name. */
export const MAX_USERNAME_LENGTH = 64;
export const MAX_NAME_LENGTH = 80;

/** Throws if a new password is too short. Counted in characters, as the server does. */
export function checkPassword(password: string) {
	if ([...password].length < MIN_PASSWORD_LENGTH)
		throw new UserError(`The password must be at least ${MIN_PASSWORD_LENGTH} characters.`);
}

/** The username you sign in with: your Matrix ID without the @ and server. */
export function username(userId: string): string {
	return userId.replace(/^@/, '').split(':')[0];
}

/** Turns your guest account into one you sign in to with your username and this password. */
export async function upgradeGuest(password: string): Promise<void> {
	const s = session.matrix;
	if (!s) throw new UserError('Sign in as a guest to create an account.');
	checkPassword(password);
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
	if (!file.type.startsWith('image/')) throw new UserError('Choose an image file.');
	if (file.size > MAX_PICTURE_BYTES) throw new UserError('The picture can be at most 10 MB.');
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

/** Returns the address trimmed, or throws if it doesn't look like one. */
export function checkEmail(address: string): string {
	const email = address.trim();
	if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email))
		throw new UserError("That email doesn't look right.");
	return email;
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
	const email = checkEmail(address);
	const client = getClient();
	const clientSecret = client.generateClientSecret();
	const { sid } = await client.requestAdd3pidEmailToken(email, clientSecret, 1);
	return { address: email, sid, clientSecret };
}

/**
 * Adds a confirmed address to your account. Synapse asks for your password
 * again before changing how the account can be recovered.
 */
export async function confirmEmail(pending: PendingEmail, password: string): Promise<void> {
	const client = getClient();
	const body: IAddThreePidOnlyBody = { sid: pending.sid, client_secret: pending.clientSecret };
	try {
		await withPassword(password, (auth) =>
			client.addThreePidOnly(auth ? { ...body, auth: auth as IAddThreePidOnlyBody['auth'] } : body)
		);
	} catch (e) {
		if (e instanceof MatrixError) {
			if (e.errcode === 'M_FORBIDDEN') throw new UserError('Wrong password.');
			// Synapse also sends no link, without saying so, when another account has the address.
			if (e.errcode === 'M_THREEPID_AUTH_FAILED')
				throw new UserError(
					"The link hasn't been opened yet. Check your inbox. If no email came, another account may already have this address."
				);
			if (e.errcode === 'M_THREEPID_IN_USE')
				throw new UserError('That email is already used by another account.');
		}
		throw e;
	}
}

/** Removes an email address from your account. */
export async function removeEmail(address: string): Promise<void> {
	await getClient().deleteThreePid('email', address);
}

/**
 * Forgotten password: asks Synapse to send a link to the address, if an
 * account has it. Synapse doesn't say whether one does. Once the link is
 * opened, finish with resetPassword.
 */
export async function requestPasswordReset(address: string): Promise<PendingEmail> {
	const email = checkEmail(address);
	const client = signedOutClient();
	const clientSecret = client.generateClientSecret();
	const { sid } = await client.requestPasswordEmailToken(email, clientSecret, 1);
	return { address: email, sid, clientSecret };
}

/**
 * Gives the account the new password once the link is opened, then signs in
 * with it. Other devices stay signed in.
 */
export async function resetPassword(pending: PendingEmail, password: string): Promise<void> {
	checkPassword(password);
	try {
		await signedOutClient().setPassword(
			{
				type: 'm.login.email.identity',
				threepid_creds: { sid: pending.sid, client_secret: pending.clientSecret }
			},
			password,
			false
		);
	} catch (e) {
		if (e instanceof MatrixError && e.httpStatus === 401)
			throw new UserError("The link hasn't been opened yet. Check your inbox.");
		throw e;
	}
	try {
		await login(pending.address, password);
	} catch {
		throw new UserError('Your new password is set, but signing in failed. Sign in with it.');
	}
}

const NOTIFICATIONS = 'hyggr.notifications';

/** Your notification settings, which the Go server reads before emailing you. */
interface NotificationSettings {
	/** An email when an event's date or place changes. Unset means yes. */
	eventChanges?: boolean;
}

declare module 'matrix-js-sdk' {
	interface AccountDataEvents {
		[NOTIFICATIONS]: NotificationSettings;
	}
}

/**
 * Calls onChange with whether you get an email when one of your events' date
 * or place changes: now, and again whenever that changes, e.g. once the sync
 * brings the saved setting. Returns a function that stops it.
 */
export function watchEmailsOnEventChanges(onChange: (on: boolean) => void): () => void {
	const client = getClient();
	const update = () =>
		onChange(
			client.getAccountData(NOTIFICATIONS)?.getContent<NotificationSettings>()?.eventChanges !==
				false
		);
	const listener = (event: MatrixEvent) => {
		if (event.getType() === NOTIFICATIONS) update();
	};
	update();
	client.on(ClientEvent.AccountData, listener);
	return () => client.off(ClientEvent.AccountData, listener);
}

export async function setEmailsOnEventChanges(on: boolean): Promise<void> {
	const client = getClient();
	const settings = client.getAccountData(NOTIFICATIONS)?.getContent<NotificationSettings>();
	await client.setAccountData(NOTIFICATIONS, { ...settings, eventChanges: on });
}
