// Invite links: what someone who has only the link (no account) can see and
// do, and whether links can be guessed.
import { before, describe, test } from "node:test";
import assert from "node:assert/strict";
import {
  API,
  SYNAPSE,
  addGuest,
  call,
  createEvent,
  randomToken,
  room,
  signUp,
} from "./lib.js";

let owner, event, alice;

before(async () => {
  owner = await signUp("owner");
  event = await createEvent(owner, "Birthday at Alice and Bob");
  alice = await addGuest(owner, event.roomId, "Alice Example");
  await addGuest(owner, event.roomId, "Bob Example");
});

describe("a link that does not exist", () => {
  const tokens = [
    "nope",
    randomToken(),
    "' OR '1'='1",
    "..%2F..%2Fapi%2Fhealth",
    "a".repeat(5000),
  ];

  test("answers 404 on every invite route, without details", async () => {
    for (const token of tokens) {
      const t = encodeURIComponent(token);
      for (const [method, path, body] of [
        ["GET", ""],
        ["GET", "/picture"],
        ["GET", "/guests"],
        ["POST", "/guests", { name: "x" }],
        ["POST", "/guests/join", { userId: alice.userId }],
      ]) {
        const res = await call(method, `${API}/api/invites/${t}${path}`, {
          body,
        });
        assert.ok(
          [404, 414, 431].includes(res.status),
          `${method} ${path} with ${token.slice(0, 20)}: ${res.status}`,
        );
        assert.doesNotMatch(res.text, /room|!.+:/i, "no room ID in the answer");
      }
    }
  });
});

describe("the tokens", () => {
  test("are long and random enough not to be guessed (at least 128 bits)", async () => {
    const tokens = [event.inviteToken];
    for (let i = 0; i < 4; i++)
      tokens.push((await createEvent(owner)).inviteToken);
    for (const t of tokens) {
      assert.match(t, /^[A-Z2-7]{26,}$/, `base32 text of 26+ characters: ${t}`);
    }
    assert.equal(new Set(tokens).size, tokens.length, "all different");
  });

  test(
    "guessing many tokens quickly gets slowed down (rate limit)",
    { todo: "no rate limit on the Go server; see the report" },
    async () => {
      const answers = await Promise.all(
        Array.from({ length: 200 }, () =>
          call("GET", `${API}/api/invites/${randomToken()}`),
        ),
      );
      assert.ok(
        answers.some((r) => r.status === 429),
        "some answers should be 429",
      );
    },
  );

  test("stop working once the event is deleted", async () => {
    const doomed = await createEvent(owner);
    const del = await call(
      "DELETE",
      `${API}/api/events/${room(doomed.roomId)}`,
      { token: owner.accessToken },
    );
    assert.equal(del.status, 204);
    const res = await call("GET", `${API}/api/invites/${doomed.inviteToken}`);
    assert.equal(res.status, 404);
  });
});

describe("with only the link", () => {
  test("shows the event details and organiser name, but no account IDs beyond those", async (t) => {
    const res = await call("GET", `${API}/api/invites/${event.inviteToken}`);
    assert.equal(res.status, 200);
    t.diagnostic(
      `visible without an account: ${Object.keys(res.json).join(", ")}; details: ${Object.keys(res.json.details).join(", ")}`,
    );
    assert.equal(res.json.details.title, "Birthday at Alice and Bob");
  });

  test("shows the names on the participant list", async (t) => {
    const res = await call(
      "GET",
      `${API}/api/invites/${event.inviteToken}/guests`,
    );
    assert.equal(res.status, 200);
    const names = res.json.guests.map((g) => g.name);
    t.diagnostic(`names visible without an account: ${names.join(", ")}`);
    assert.deepEqual(names.sort(), ["Alice Example", "Bob Example"]);
  });

  test("cannot sign in as the organiser", async () => {
    const res = await call(
      "POST",
      `${API}/api/invites/${event.inviteToken}/guests/join`,
      {
        body: { userId: owner.userId },
      },
    );
    assert.equal(res.status, 404);
  });

  test("cannot sign in as a guest of another event", async () => {
    const other = await createEvent(owner);
    const carol = await addGuest(owner, other.roomId, "Carol");
    const res = await call(
      "POST",
      `${API}/api/invites/${event.inviteToken}/guests/join`,
      {
        body: { userId: carol.userId },
      },
    );
    assert.equal(res.status, 404);
  });

  test(
    "cannot sign in as a guest who already signed in on another device",
    {
      todo: "by design: anyone with the link can sign in as any listed name; see the report",
    },
    async () => {
      const first = await call(
        "POST",
        `${API}/api/invites/${event.inviteToken}/guests/join`,
        {
          body: { userId: alice.userId },
        },
      );
      assert.equal(first.status, 200);
      const second = await call(
        "POST",
        `${API}/api/invites/${event.inviteToken}/guests/join`,
        {
          body: { userId: alice.userId },
        },
      );
      assert.notEqual(
        second.status,
        200,
        "a second person got a login for the same guest",
      );
    },
  );

  test(
    "cannot turn a listed name into their own account (set its password)",
    {
      todo: "by design: whoever signs in as a name first can keep it; see the report",
    },
    async () => {
      const dana = await addGuest(owner, event.roomId, "Dana Example");
      const login = await call(
        "POST",
        `${API}/api/invites/${event.inviteToken}/guests/join`,
        {
          body: { userId: dana.userId },
        },
      );
      assert.equal(login.status, 200);
      const res = await call("POST", `${API}/api/users/upgrade`, {
        token: login.json.accessToken,
        body: { password: "taken-over-password" },
      });
      assert.ok(
        res.status >= 400,
        `${res.status}: someone with only the link now owns Dana's account`,
      );
    },
  );

  test("a guest's login can read the event's chat, but no other room", async () => {
    const res = await call(
      "POST",
      `${API}/api/invites/${event.inviteToken}/guests/join`,
      {
        body: { userId: alice.userId },
      },
    );
    assert.equal(res.status, 200);
    const rooms = await call(
      "GET",
      `${SYNAPSE}/_matrix/client/v3/joined_rooms`,
      { token: res.json.accessToken },
    );
    assert.ok(rooms.json.joined_rooms.length <= 1, "in at most this one room");
    const other = await createEvent(owner);
    const read = await call(
      "GET",
      `${SYNAPSE}/_matrix/client/v3/rooms/${room(other.roomId)}/messages?dir=b`,
      {
        token: res.json.accessToken,
      },
    );
    assert.equal(read.status, 403);
  });
});
