// Turns any error into a message for the user. Errors from the network,
// Synapse (through matrix-js-sdk), the browser and bugs carry details meant
// for developers, e.g. "MatrixError: [403] ... (https://...)": those get a
// plain message instead, and their details go to the console.

import { ConnectionError, HTTPError } from 'matrix-js-sdk';
import { ApiError } from './api.ts';

/** An error whose message is written for the user, e.g. "Enter a title.". */
export class UserError extends Error {}

export const SIGNED_OUT = "You've been signed out. Sign in again.";
const OFFLINE = "Couldn't connect. Check your internet connection and try again.";
const SERVER_PROBLEM = 'Something went wrong on our side. Try again in a moment.';
const UNKNOWN = 'Something went wrong. Try again.';

/** A message for the user about what went wrong. */
export function errorMessage(e: unknown): string {
	if (e instanceof UserError || (e instanceof ApiError && e.fromServer)) return e.message;
	console.error(e);
	// MatrixError is an HTTPError; Synapse's errcodes match their statuses.
	if (e instanceof ApiError || e instanceof HTTPError) {
		return byStatus(e instanceof ApiError ? e.status : e.httpStatus);
	}
	if (e instanceof ConnectionError || isFetchFailure(e)) return OFFLINE;
	return UNKNOWN;
}

function byStatus(status: number | undefined): string {
	switch (status) {
		case 401:
			return SIGNED_OUT;
		case 403:
			return "You're not allowed to do that.";
		case 413:
			return 'That file is too large.';
		case 429:
			return "You're doing that too often. Wait a moment and try again.";
	}
	return status !== undefined && status >= 500 ? SERVER_PROBLEM : UNKNOWN;
}

// What fetch() rejects with when there's no connection: a TypeError whose
// message differs per browser.
function isFetchFailure(e: unknown): boolean {
	return (
		e instanceof TypeError &&
		/failed to fetch|networkerror|load failed|network request failed/i.test(e.message)
	);
}
