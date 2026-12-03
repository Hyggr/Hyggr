// Turns any error into a message for the user. Errors from the network,
// Synapse (through matrix-js-sdk) and the browser carry details meant for
// developers, e.g. "MatrixError: [403] ... (https://...)": those get a plain
// message instead, and their details go to the console.

import { ConnectionError, HTTPError, MatrixError } from 'matrix-js-sdk';
import { ApiError } from './api.ts';

export const OFFLINE = "Couldn't connect. Check your internet connection and try again.";
export const SERVER_PROBLEM = 'Something went wrong on our side. Try again in a moment.';
export const TOO_OFTEN = "You're doing that too often. Wait a moment and try again.";
export const NOT_ALLOWED = "You're not allowed to do that.";
export const SIGNED_OUT = "You've been signed out. Sign in again.";
export const UNKNOWN = 'Something went wrong. Try again.';

/** A message for the user about what went wrong. */
export function errorMessage(e: unknown): string {
	const message = known(e);
	if (message === undefined) {
		console.error(e);
		return UNKNOWN;
	}
	if (message !== (e as Error).message) console.error(e);
	return message;
}

function known(e: unknown): string | undefined {
	if (e instanceof ApiError) {
		// Our server's own messages are written for users.
		if (e.fromServer) return e.message;
		return byStatus(e.status) ?? SERVER_PROBLEM;
	}
	if (e instanceof MatrixError) {
		switch (e.errcode) {
			case 'M_FORBIDDEN':
				return NOT_ALLOWED;
			case 'M_LIMIT_EXCEEDED':
				return TOO_OFTEN;
			case 'M_TOO_LARGE':
				return 'That file is too large.';
			case 'M_UNKNOWN_TOKEN':
			case 'M_MISSING_TOKEN':
				return SIGNED_OUT;
		}
		return byStatus(e.httpStatus) ?? UNKNOWN;
	}
	if (e instanceof HTTPError) return byStatus(e.httpStatus) ?? SERVER_PROBLEM;
	if (e instanceof ConnectionError || isFetchFailure(e)) return OFFLINE;
	// Thrown by our own code with a message for the user, e.g. "Enter a title.".
	// Other kinds (TypeError, ...) are bugs.
	if (e instanceof Error && e.constructor === Error) return e.message;
	return undefined;
}

function byStatus(status: number | undefined): string | undefined {
	if (status === undefined) return undefined;
	if (status === 401) return SIGNED_OUT;
	if (status === 403) return NOT_ALLOWED;
	if (status === 413) return 'That file is too large.';
	if (status === 429) return TOO_OFTEN;
	if (status >= 500) return SERVER_PROBLEM;
	return undefined;
}

// What fetch() rejects with when there's no connection: a TypeError whose
// message differs per browser.
function isFetchFailure(e: unknown): boolean {
	return (
		e instanceof TypeError &&
		/failed to fetch|networkerror|load failed|network request failed/i.test(e.message)
	);
}
