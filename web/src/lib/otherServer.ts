// Joining an event with an account on another Matrix homeserver, such as
// another Hyggr instance. This page signs in to that homeserver only long
// enough to prove who you are and to join the event's room, then signs out
// again: you use the event from your own Matrix app (or your own Hyggr).
//
// Our server never sees your password or an access token: it gets an OpenID
// token, which only says who you are, and checks it with your homeserver.

import {
	AutoDiscovery,
	ConnectionError,
	createClient,
	HTTPError,
	MatrixError,
	type MatrixClient
} from 'matrix-js-sdk';
import { api } from './api.ts';
import { UserError } from './errors.ts';

export interface OtherServerJoin {
	/** The account that joined, e.g. "@alice:example.org". */
	userId: string;
	/** A matrix.to link that opens the event in the person's Matrix app. */
	link: string;
}

/**
 * Splits a Matrix ID, with or without its "@", into its username and server
 * name, or returns null if it isn't one.
 */
export function parseMatrixId(id: string): { username: string; serverName: string } | null {
	const m = /^@?([^:\s@]+):([^\s/]+)$/.exec(id.trim());
	return m ? { username: m[1], serverName: m[2] } : null;
}

/**
 * Joins the event an invite link leads to with the Matrix account matrixId on
 * another homeserver, signing in to it with its password. Returns the account
 * and a link to open the event with.
 */
export async function joinFromOtherServer(
	token: string,
	matrixId: string,
	password: string
): Promise<OtherServerJoin> {
	const id = parseMatrixId(matrixId);
	if (!id) throw new UserError('Enter your Matrix ID, like @alice:example.org.');
	const server = id.serverName;
	// Independent of our server name, so looked up meanwhile.
	const homeserver = findHomeserver(server);
	homeserver.catch(() => {});
	const ours = (await api.config()).serverName;
	if (server === ours) throw new UserError('That account is on this server. Sign in instead.');
	const baseUrl = await homeserver;

	// What their homeserver failing at each step means for the person: its
	// errors would otherwise read as Hyggr's own (e.g. "You've been signed out").
	const failed = {
		reach: `Couldn't reach the Matrix server ${server}.`,
		signIn: `${server} wouldn't sign you in. Try again in a moment.`,
		confirm: `${server} wouldn't confirm who you are. Try again.`,
		join: `${server} couldn't join the event. Try again in a moment.`
	};
	let step: keyof typeof failed = 'reach';
	let client: MatrixClient | null = null;
	try {
		const signedOut = createClient({ baseUrl });
		const flows = await signedOut.loginFlows();
		if (!flows.flows.some((f) => f.type === 'm.login.password')) {
			throw new UserError(
				`${server} only lets you sign in on its own page, which Hyggr can't do yet.`
			);
		}
		step = 'signIn';
		const login = await signedOut.loginRequest({
			type: 'm.login.password',
			identifier: { type: 'm.id.user', user: `@${id.username}:${server}` },
			password,
			initial_device_display_name: 'Hyggr (joining an event)'
		});
		client = createClient({
			baseUrl,
			accessToken: login.access_token,
			userId: login.user_id,
			deviceId: login.device_id
		});
		step = 'confirm';
		const openId = await client.getOpenIdToken();
		const { roomId } = await api.joinWithOpenId(
			token,
			openId.access_token,
			openId.matrix_server_name
		);
		step = 'join';
		await client.joinRoom(roomId, { viaServers: [ours] });
		return {
			userId: login.user_id,
			link: `https://matrix.to/#/${encodeURIComponent(roomId)}?via=${encodeURIComponent(ours)}`
		};
	} catch (e) {
		if (step === 'signIn' && e instanceof MatrixError && e.errcode === 'M_FORBIDDEN') {
			throw new UserError('Wrong Matrix ID or password.');
		}
		if (e instanceof HTTPError || e instanceof ConnectionError) {
			console.error(e);
			throw new UserError(failed[step]);
		}
		throw e;
	} finally {
		// The device was only for joining; nobody needs to wait for it to go.
		client?.logout().catch(() => {});
	}
}

/** Where a server name's homeserver serves the client API. */
async function findHomeserver(serverName: string): Promise<string> {
	const homeserver = (await AutoDiscovery.findClientConfig(serverName))['m.homeserver'];
	if (homeserver.state === AutoDiscovery.SUCCESS && homeserver.base_url) {
		return homeserver.base_url;
	}
	// A .well-known/matrix/client that points somewhere wrong.
	if (homeserver.state === AutoDiscovery.FAIL_ERROR) {
		throw new UserError(`Couldn't find the Matrix server ${serverName}.`);
	}
	// None, or one we can't read: try the server name itself.
	return `https://${serverName}`;
}
