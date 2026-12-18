// What the server does with input that is too big, malformed or hostile.
import { before, describe, test } from "node:test";
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { API, call, createEvent, room, signUp } from "./lib.js";

let user;

before(async () => {
  user = await signUp("input");
});

/** Answers from a server shouldn't give away how it is built. */
function assertNoInternals(res) {
  assert.doesNotMatch(
    res.text,
    /goroutine|panic|\.go:\d+|pq:|sql|postgres|stack/i,
    res.text,
  );
}

describe("request bodies", () => {
  test("over 1 MiB are refused with 413", async () => {
    const res = await call("POST", `${API}/api/events`, {
      token: user.accessToken,
      body: JSON.stringify({
        title: "x",
        description: "a".repeat(2 * 1024 * 1024),
      }),
    });
    assert.equal(res.status, 413);
  });

  test("that are not JSON are refused with 400", async () => {
    for (const body of ["{", "not json", "[]", '"x"', '{"title": 1}']) {
      const res = await call("POST", `${API}/api/events`, {
        token: user.accessToken,
        body,
      });
      assert.equal(res.status, 400, body);
      assertNoInternals(res);
    }
  });

  test("with fields the server does not know are refused (no mass assignment)", async () => {
    const res = await call("POST", `${API}/api/events`, {
      token: user.accessToken,
      body: { title: "x", organizer: "@someone:localhost", isAdmin: true },
    });
    assert.equal(res.status, 400);
  });
});

describe("fields", () => {
  test("that are too long are refused", async () => {
    for (const body of [
      { title: "a".repeat(121) },
      { title: "x", description: "a".repeat(2001) },
      { title: "x", location: "a".repeat(201) },
      { title: "   " },
      { title: "x", date: "tomorrow" },
    ]) {
      const res = await call("POST", `${API}/api/events`, {
        token: user.accessToken,
        body,
      });
      assert.equal(res.status, 400, JSON.stringify(body).slice(0, 60));
    }
  });

  test("usernames with odd characters are refused", async () => {
    for (const username of [
      "<script>",
      "a b",
      "_admin",
      "Ölaf",
      "x".repeat(65),
      "@x:evil.org",
    ]) {
      const res = await call("POST", `${API}/api/users`, {
        body: { username, password: "long-enough-password" },
      });
      assert.equal(res.status, 400, username);
    }
  });

  test("passwords shorter than 8 characters are refused", async () => {
    const res = await call("POST", `${API}/api/users`, {
      body: { username: `short${Date.now()}`, password: "short" },
    });
    assert.equal(res.status, 400);
  });

  test(
    "common, guessable passwords are refused",
    { todo: "only the length is checked; see the report" },
    async () => {
      const res = await call("POST", `${API}/api/users`, {
        body: { username: `weak${Date.now()}`, password: "password" },
      });
      assert.equal(res.status, 400);
    },
  );

  test("HTML in an event title is stored as text, not run", async () => {
    const title = "<img src=x onerror=alert(1)>";
    const event = await createEvent(user, title);
    const tokenRes = await call(
      "GET",
      `${API}/api/invites/${event.inviteToken}`,
    );
    assert.equal(tokenRes.json.details.title, title, "kept as typed");
    assert.match(
      tokenRes.headers.get("content-type"),
      /^application\/json/,
      "served as JSON, not HTML",
    );
  });
});

describe("room IDs in the path", () => {
  test("that are not events are refused, without details", async () => {
    for (const id of [
      "!nope:localhost",
      "..",
      "%00",
      "!x' OR 1=1--:localhost",
    ]) {
      const res = await call("DELETE", `${API}/api/events/${room(id)}`, {
        token: user.accessToken,
      });
      // ".." is cleaned out of the path, which then matches no DELETE route (405).
      assert.ok([400, 404, 405].includes(res.status), `${id}: ${res.status}`);
      assertNoInternals(res);
    }
  });
});

describe("the web app", () => {
  test("never puts text into the page as HTML ({@html} or innerHTML)", () => {
    const found = [];
    const walk = (dir) => {
      for (const entry of readdirSync(dir, { withFileTypes: true })) {
        const path = join(dir, entry.name);
        if (entry.isDirectory()) walk(path);
        else if (/\.(svelte|ts|js)$/.test(entry.name)) {
          if (
            /\{@html|\.innerHTML\s*=|outerHTML\s*=|insertAdjacentHTML/.test(
              readFileSync(path, "utf8"),
            )
          )
            found.push(path);
        }
      }
    };
    walk(fileURLToPath(new URL("../web/src", import.meta.url)));
    assert.deepEqual(found, []);
  });
});
