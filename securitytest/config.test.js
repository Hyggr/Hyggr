// How Hyggr is set up: the production web server and Synapse configs, and the
// push gateway that anyone on the internet can post to.
import { describe, test } from "node:test";
import assert from "node:assert/strict";
import { createECDH, randomBytes } from "node:crypto";
import { readFileSync } from "node:fs";
import { API, call } from "./lib.js";

const file = (path) =>
  readFileSync(new URL(`../${path}`, import.meta.url), "utf8");
const site = file("caddy/site.caddy");

describe("production web server (caddy/site.caddy)", () => {
  test("doesn't route Synapse's admin API", () => {
    assert.doesNotMatch(
      site.replace(/#.*$/gm, ""),
      /_synapse\/admin|_synapse\/\*/,
    );
  });

  for (const header of [
    "Content-Security-Policy",
    "Strict-Transport-Security",
    "X-Frame-Options|frame-ancestors",
    "Referrer-Policy",
    "X-Content-Type-Options",
  ]) {
    test(
      `sends ${header.split("|")[0]}`,
      { todo: "no security headers are set; see the report" },
      () => {
        assert.match(site, new RegExp(header, "i"));
      },
    );
  }
});

describe("production setup (compose.prod.yml)", () => {
  const compose = file("compose.prod.yml");

  test("publishes only the web server (Caddy) ports", () => {
    const published = [
      ...compose.matchAll(/^\s{4}ports:\n((?:\s{6}- .*\n)+)/gm),
    ];
    assert.equal(published.length, 1, "one service with ports");
    assert.match(
      compose
        .slice(0, published[0].index)
        .split(/\n  (?=\w)/)
        .pop(),
      /^caddy:/,
    );
  });

  test("takes passwords and secrets from .env, which git ignores", () => {
    assert.match(compose, /POSTGRES_PASSWORD: \$\{POSTGRES_PASSWORD:\?/);
    assert.match(compose, /HYGGR_SHARED_SECRET: \$\{HYGGR_SHARED_SECRET:\?/);
    assert.match(file(".gitignore"), /^\.env$/m);
  });
});

describe("Synapse config", () => {
  test("has public sign-up turned off", () => {
    assert.match(
      file("synapse/homeserver.yaml"),
      /^enable_registration: false/m,
    );
  });

  test("keeps the development secret out of production", () => {
    assert.doesNotMatch(
      file("synapse/prod.yaml"),
      /registration_shared_secret:/,
    );
    assert.match(file("synapse/prod.yaml"), /registration_shared_secret_path:/);
  });
});

describe("Go server", () => {
  test("doesn't let other websites read its answers (no CORS headers)", async () => {
    const res = await call("GET", `${API}/api/config`, {
      headers: { Origin: "https://evil.example" },
    });
    assert.equal(res.headers.get("access-control-allow-origin"), null);
  });

  test("the push gateway won't post to addresses that aren't push services (SSRF)", async () => {
    const ecdh = createECDH("prime256v1");
    ecdh.generateKeys();
    const pushkey = ecdh.getPublicKey().toString("base64url");
    const targets = [
      "http://127.0.0.1:5432/",
      "https://localhost/",
      "https://169.254.169.254/latest/meta-data/",
      "https://evil.example/push",
      "https://fcm.googleapis.com.evil.example/x",
    ];
    for (const endpoint of targets) {
      const res = await call("POST", `${API}/_matrix/push/v1/notify`, {
        body: {
          notification: {
            event_id: "$x",
            room_id: "!x:localhost",
            type: "m.room.message",
            content: { msgtype: "m.text", body: "hi" },
            devices: [
              {
                app_id: "hyggr.web",
                pushkey,
                data: { endpoint, auth: randomBytes(16).toString("base64url") },
              },
            ],
          },
        },
      });
      assert.equal(res.status, 200);
      assert.deepEqual(
        res.json.rejected,
        [pushkey],
        `${endpoint} should be refused`,
      );
    }
  });
});
