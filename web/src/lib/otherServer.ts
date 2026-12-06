// Joining an event with an account on another Matrix homeserver, such as
// another Hyggr instance. This page signs in to that homeserver only long
// enough to prove who you are and to join the event's room, then signs out
// again: you use the event from your own Matrix app (or your own Hyggr).
//
// Our server never sees your password or an access token: it gets an OpenID
// token, which only says who you are, and checks it with your homeserver.

import { AutoDiscovery, createClient, HTTPError, MatrixError } from 'matrix-js-sdk';
import { api } from './api.ts';
import { UserError } from './errors.ts';

export interface OtherServerJoin {
	roomId: string;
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
 * another homeserver, signing in to it with its password. Returns the event's
 * room and a link to open it with.
 */
export async function joinFromOtherServer(
	token: string,
	matrixId: string,
	password: string
): Promise<OtherServerJoin> {
	const id = parseMatrixId(matrixId);
	if (!id) throw new UserError('Enter your Matrix ID, like @alice:example.org.');
	if (id.serverName === (await api.config()).serverName) {
		throw new UserError('That account is on this server. Sign in instead.');
	}

	const baseUrl = await findHomeserver(id.serverName);
	const signedOut = createClient({ baseUrl });
	const flows = await signedOut.loginFlows().catch(() => {
		throw new UserError(`Couldn't reach the Matrix server ${id.serverName}.`);
	});
	if (!flows.flows.some((f) => f.type === 'm.login.password')) {
		throw new UserError(
			`${id.serverName} only lets you sign in on its own page, which Hyggr can't do yet.`
		);
	}
	const login = await signedOut
		.loginRequest({
			type: 'm.login.password',
			identifier: { type: 'm.id.user', user: `@${id.username}:${id.serverName}` },
			password,
			initial_device_display_name: 'Hyggr (joining an event)'
		})
		.catch((e) => {
			if (e instanceof MatrixError && e.errcode === 'M_FORBIDDEN') {
				throw new UserError('Wrong Matrix ID or password.');
			}
			throw e;
		});

	const client = createClient({
		baseUrl,
		accessToken: login.access_token,
		userId: login.user_id,
		deviceId: login.device_id
	});
	try {
		const openId = await client
			.getOpenIdToken()
			.catch(theirError(`${id.serverName} wouldn't confirm who you are. Try again.`));
		const joined = await api.joinWithOpenId(token, openId.access_token, openId.matrix_server_name);
		await client
			.joinRoom(joined.roomId, { viaServers: [joined.serverName] })
			.catch(theirError(`${id.serverName} couldn't join the event. Try again in a moment.`));
		return {
			roomId: joined.roomId,
			userId: login.user_id,
			link: `https://matrix.to/#/${encodeURIComponent(joined.roomId)}?via=${encodeURIComponent(joined.serverName)}`
		};
	} finally {
		// The device was only for joining.
		await client.logout().catch(() => {});
	}
}

/**
 * Turns an error response from the other homeserver into a message, so it isn't
 * shown as if it came from Hyggr (e.g. "You've been signed out").
 */
function theirError(message: string) {
	return (e: unknown): never => {
		if (!(e instanceof HTTPError)) throw e;
		console.error(e);
		throw new UserError(message);
	};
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
