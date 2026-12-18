// Who may do what to an event: people who aren't signed in, someone signed in
// who isn't in the event, and a guest account.
import { before, describe, test } from "node:test";
import assert from "node:assert/strict";
import {
  API,
  SYNAPSE,
  addGuest,
  call,
  createEvent,
  join,
  room,
  signUp,
} from "./lib.js";

let owner, stranger, event;

before(async () => {
  owner = await signUp("owner");
  stranger = await signUp("stranger");
  event = await createEvent(owner);
});

describe("without signing in", () => {
  const routes = () => [
    ["POST", `${API}/api/events`, { title: "x" }],
    ["DELETE", `${API}/api/events/${room(event.roomId)}`],
    ["POST", `${API}/api/events/${room(event.roomId)}/guests`, { name: "x" }],
    ["GET", `${API}/api/events/${room(event.roomId)}/guests`],
    ["GET", `${API}/api/events/${room(event.roomId)}/invite`],
    [
      "DELETE",
      `${API}/api/events/${room(event.roomId)}/participants/${encodeURIComponent(owner.userId)}`,
    ],
    ["POST", `${API}/api/invites/${event.inviteToken}/join`],
    [
      "POST",
      `${API}/api/invites/${event.inviteToken}/guests/claim`,
      { userId: "x" },
    ],
    ["POST", `${API}/api/users/upgrade`, { password: "long-enough-password" }],
  ];

  test("every route that changes or reveals an event answers 401", async () => {
    for (const [method, url, body] of routes()) {
      const res = await call(method, url, { body });
      assert.equal(res.status, 401, `${method} ${url}`);
    }
  });

  test("a made-up access token answers 401", async () => {
    for (const [method, url, body] of routes()) {
      const res = await call(method, url, { body, token: "syt_made_up_token" });
      assert.equal(res.status, 401, `${method} ${url}`);
    }
  });
});

describe("signed in, but not in the event", () => {
  test("cannot delete it", async () => {
    const res = await call(
      "DELETE",
      `${API}/api/events/${room(event.roomId)}`,
      { token: stranger.accessToken },
    );
    assert.equal(res.status, 403);
  });

  test("cannot add people to its participant list", async () => {
    const res = await call(
      "POST",
      `${API}/api/events/${room(event.roomId)}/guests`,
      {
        token: stranger.accessToken,
        body: { name: "Intruder" },
      },
    );
    assert.equal(res.status, 403);
  });

  test("cannot remove its organiser", async () => {
    const res = await call(
      "DELETE",
      `${API}/api/events/${room(event.roomId)}/participants/${encodeURIComponent(owner.userId)}`,
      { token: stranger.accessToken },
    );
    assert.equal(res.status, 403);
  });

  test("cannot see its participant list", async () => {
    const res = await call(
      "GET",
      `${API}/api/events/${room(event.roomId)}/guests`,
      { token: stranger.accessToken },
    );
    assert.equal(res.status, 403);
  });

  test("cannot get its invite link", async () => {
    const res = await call(
      "GET",
      `${API}/api/events/${room(event.roomId)}/invite`,
      { token: stranger.accessToken },
    );
    assert.equal(res.status, 403);
  });

  test("cannot join its room without being invited", async () => {
    const res = await call(
      "POST",
      `${SYNAPSE}/_matrix/client/v3/join/${room(event.roomId)}`,
      {
        token: stranger.accessToken,
        body: {},
      },
    );
    assert.equal(res.status, 403);
  });

  test("cannot read its messages", async () => {
    const res = await call(
      "GET",
      `${SYNAPSE}/_matrix/client/v3/rooms/${room(event.roomId)}/messages?dir=b`,
      {
        token: stranger.accessToken,
      },
    );
    assert.equal(res.status, 403);
  });

  test("cannot send messages to it", async () => {
    const res = await call(
      "PUT",
      `${SYNAPSE}/_matrix/client/v3/rooms/${room(event.roomId)}/send/m.room.message/t1`,
      {
        token: stranger.accessToken,
        body: { msgtype: "m.text", body: "hi" },
      },
    );
    assert.equal(res.status, 403);
  });

  test("cannot change its details", async () => {
    const res = await call(
      "PUT",
      `${SYNAPSE}/_matrix/client/v3/rooms/${room(event.roomId)}/state/m.room.name/`,
      {
        token: stranger.accessToken,
        body: { name: "Taken over" },
      },
    );
    assert.equal(res.status, 403);
  });
});

describe("a participant who is not an organiser", () => {
  test("cannot delete the event or remove people", async () => {
    const member = await signUp("member");
    const res = await call(
      "POST",
      `${API}/api/invites/${event.inviteToken}/join`,
      { token: member.accessToken },
    );
    assert.equal(res.status, 200);
    await join(member, event.roomId);

    const del = await call(
      "DELETE",
      `${API}/api/events/${room(event.roomId)}`,
      { token: member.accessToken },
    );
    assert.equal(del.status, 403);
    const kick = await call(
      "DELETE",
      `${API}/api/events/${room(event.roomId)}/participants/${encodeURIComponent(owner.userId)}`,
      { token: member.accessToken },
    );
    assert.equal(kick.status, 403);
  });
});

describe("a guest account (made from the participant list)", () => {
  let guest;
  before(async () => {
    const { userId } = await addGuest(owner, event.roomId, "Guest");
    const res = await call(
      "POST",
      `${API}/api/invites/${event.inviteToken}/guests/join`,
      { body: { userId } },
    );
    assert.equal(res.status, 200);
    guest = res.json;
  });

  test("cannot create events", async () => {
    const res = await call("POST", `${API}/api/events`, {
      token: guest.accessToken,
      body: { title: "x" },
    });
    assert.equal(res.status, 403);
  });

  test("cannot use its account to join another event's link", async () => {
    const other = await createEvent(owner, "Other event");
    const res = await call(
      "POST",
      `${API}/api/invites/${other.inviteToken}/join`,
      { token: guest.accessToken },
    );
    assert.equal(res.status, 403);
  });
});

describe("Synapse", () => {
  test("has public sign-up turned off", async () => {
    const res = await call("POST", `${SYNAPSE}/_matrix/client/v3/register`, {
      body: {
        username: "sneaky",
        password: "sneaky-password",
        auth: { type: "m.login.dummy" },
      },
    });
    assert.equal(res.status, 403);
  });

  test("refuses its admin API to a normal user's token", async () => {
    const res = await call(
      "GET",
      `${SYNAPSE}/_synapse/admin/v2/users?limit=1`,
      { token: stranger.accessToken },
    );
    assert.equal(res.status, 403);
  });

  test("lists no event rooms in the public room directory", async () => {
    const res = await call("GET", `${SYNAPSE}/_matrix/client/v3/publicRooms`, {
      token: stranger.accessToken,
    });
    assert.equal(res.status, 200);
    assert.equal(res.json.chunk.length, 0);
  });
});
