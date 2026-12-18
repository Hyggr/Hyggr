// Helpers for the security tests: requests to the Go server and Synapse
// running on this computer, as a browser or an attacker would make them.
import { randomBytes } from "node:crypto";

export const API = process.env.API_URL || "http://localhost:3000";
export const SYNAPSE = process.env.SYNAPSE_URL || "http://localhost:8008";

const run = Date.now().toString(36);
let count = 0;

/** A request; the body is sent as JSON unless it is already a string. */
export async function call(method, url, { token, body, headers = {} } = {}) {
  const res = await fetch(url, {
    method,
    headers: {
      ...(body !== undefined && { "Content-Type": "application/json" }),
      ...(token && { Authorization: `Bearer ${token}` }),
      ...headers,
    },
    body:
      body === undefined || typeof body === "string"
        ? body
        : JSON.stringify(body),
  });
  const text = await res.text();
  let json;
  try {
    json = JSON.parse(text);
  } catch {
    json = undefined;
  }
  return { status: res.status, headers: res.headers, text, json };
}

/** A new account with a password, signed in. */
export async function signUp(name = "user") {
  const username = `sec${run}-${name}-${count++}`;
  const res = await call("POST", `${API}/api/users`, {
    body: { username, password: "security-test-password", displayName: name },
  });
  if (res.status !== 201) throw new Error(`sign-up: ${res.status} ${res.text}`);
  return res.json;
}

/** A new event organised by session, with its room joined. */
export async function createEvent(session, title = "Security test event") {
  const res = await call("POST", `${API}/api/events`, {
    token: session.accessToken,
    body: { title, encrypted: false },
  });
  if (res.status !== 201)
    throw new Error(`create event: ${res.status} ${res.text}`);
  await join(session, res.json.roomId);
  const inviteToken = new URL(res.json.inviteLink).searchParams.get("token");
  return { roomId: res.json.roomId, inviteToken };
}

/** Joins a room on Synapse, as the web app does after an invite. */
export async function join(session, roomId) {
  const res = await call(
    "POST",
    `${SYNAPSE}/_matrix/client/v3/join/${encodeURIComponent(roomId)}`,
    {
      token: session.accessToken,
      body: {},
    },
  );
  if (res.status !== 200) throw new Error(`join: ${res.status} ${res.text}`);
}

/** Puts a name on an event's participant list, as its organiser. */
export async function addGuest(organizer, roomId, name) {
  const res = await call(
    "POST",
    `${API}/api/events/${encodeURIComponent(roomId)}/guests`,
    {
      token: organizer.accessToken,
      body: { name },
    },
  );
  if (res.status !== 201)
    throw new Error(`add guest: ${res.status} ${res.text}`);
  return res.json;
}

export function randomToken() {
  return randomBytes(16).toString("base64url");
}

export const room = (roomId) => encodeURIComponent(roomId);
