// Shared helpers for the k6 load tests: one "visitor" signing up, creating an
// event and chatting in it, the same calls the web app makes.
import http from "k6/http";
import { check, fail } from "k6";
import exec from "k6/execution";
import { Counter } from "k6/metrics";

export const API = __ENV.API_URL || "http://localhost:3000";
export const SYNAPSE = __ENV.SYNAPSE_URL || "http://localhost:8008";

// Synapse answers 429 when a limit in its config is hit. That is Synapse
// protecting itself, not breaking, so it is counted apart from failures.
export const rateLimited = new Counter("rate_limited");

const run = Date.now().toString(36);

// k6 only shows a route's own times when a threshold names it, so this gives
// every step of a visit one that always passes. Spread it into a test's
// thresholds.
export const perStep = Object.fromEntries(
  ["POST /api/users", "POST /api/events", "POST /join", "PUT /send"].map(
    (name) => [`http_req_duration{name:${name}}`, ["max>=0"]],
  ),
);

function params(name, token) {
  const headers = { "Content-Type": "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  return {
    headers,
    tags: { name },
    responseCallback: http.expectedStatuses({ min: 200, max: 299 }, 429),
  };
}

function ok(res, name, status) {
  if (res.status === 429) {
    rateLimited.add(1, { name });
    return false;
  }
  return check(res, { [`${name} ${status}`]: (r) => r.status === status });
}

export function signUp() {
  const username = `lt${run}-${exec.vu.idInTest}-${exec.vu.iterationInScenario}`;
  const res = http.post(
    `${API}/api/users`,
    JSON.stringify({
      username,
      password: "loadtest-password",
      displayName: "Load test",
    }),
    params("POST /api/users"),
  );
  if (!ok(res, "POST /api/users", 201))
    fail(`sign-up: ${res.status} ${res.body}`);
  return res.json();
}

export function createEvent(token) {
  const res = http.post(
    `${API}/api/events`,
    JSON.stringify({ title: "Load test event", encrypted: false }),
    params("POST /api/events", token),
  );
  if (!ok(res, "POST /api/events", 201))
    fail(`create event: ${res.status} ${res.body}`);
  return res.json().roomId;
}

export function joinRoom(token, roomId) {
  const res = http.post(
    `${SYNAPSE}/_matrix/client/v3/join/${encodeURIComponent(roomId)}`,
    "{}",
    params("POST /join", token),
  );
  if (!ok(res, "POST /join", 200)) fail(`join: ${res.status} ${res.body}`);
}

export function sendMessage(token, roomId, i) {
  const txn = `${run}-${exec.vu.idInTest}-${exec.vu.iterationInScenario}-${i}`;
  const res = http.put(
    `${SYNAPSE}/_matrix/client/v3/rooms/${encodeURIComponent(roomId)}/send/m.room.message/${txn}`,
    JSON.stringify({ msgtype: "m.text", body: `Message ${i}` }),
    params("PUT /send", token),
  );
  ok(res, "PUT /send", 200);
}

// The whole visit: sign up, create an event, join it and send a few messages.
export function visit(messages = 5) {
  const { accessToken } = signUp();
  const roomId = createEvent(accessToken);
  joinRoom(accessToken, roomId);
  for (let i = 0; i < messages; i++) sendMessage(accessToken, roomId, i);
}
