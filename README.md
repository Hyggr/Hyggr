# Hyggr

Plan events with friends on Matrix. Each event is a Matrix room.

Hyggr has three parts:

| Part | Folder | What it is |
|---|---|---|
| Web app | `web/` | The website people use. Svelte 5 and Vite. |
| Server | `server/` | Our API under `/api`, and the push gateway for notifications. Go. |
| Matrix homeserver | `synapse/` (settings only) | Synapse, which stores accounts, rooms and messages. Runs in a container. |

```
Browser ──▶ Vite :5173 ──┬── /api      ──▶ Go server :3000 ──▶ PostgreSQL (hyggr)
                         └── /_matrix  ──▶ Synapse :8008   ──▶ PostgreSQL (synapse)
```

In development, Vite serves the web app and forwards `/api`, `/_matrix` and Synapse's own pages (`/_synapse/client`), so the browser only talks to one address. In production, Caddy does the same job (see [Hosting](#hosting)).

## Getting started

You need [mise](https://mise.jdx.dev) and either Podman or Docker with compose. mise installs the right Go, Node and pnpm versions.

```sh
mise trust         # once: allow this folder's mise.toml
mise install       # Go, Node and pnpm
mise run setup     # the web app's packages
mise run up        # PostgreSQL, Synapse, Mailpit and pgweb in containers
mise run dev       # the Go server and the web app
```

Open http://localhost:5173. The page says "Connected to the server for localhost" when everything works.

Emails sent during development show up at http://localhost:8025 (Mailpit).

Look at the database at http://localhost:8081 (pgweb).

### Push notifications

The service worker only exists in a build, so `mise run dev` can't show them. To try them:

1. `mise run dev:server` (with `mise run up`). Synapse, in its container, reaches the push gateway on port 3001.
2. `cd web && pnpm build && pnpm preview --port 5173` (instead of `mise run dev:web`, so invite links, which point at :5173, still work), and open http://localhost:5173 in Chrome or Firefox. `localhost` counts as secure, so push works without HTTPS.
3. Turn on "Push notifications on this device" on the account page, and send yourself a message from another account in a private window.

Push needs the browser's own push service, so private windows and headless browsers can't subscribe. To test what the service worker shows without one, DevTools → Application → Service Workers has a "Push" button (send `{"title":"Test","body":"Hello","room_id":"!x:localhost"}`). On a phone, push needs HTTPS: use a tunnel (`cloudflared tunnel --url http://localhost:5173`) or a hosted instance. iPhones only get push in Hyggr added to the Home Screen.

## Commands

Run `mise tasks` to see them all.

| Command | What it does |
|---|---|
| `mise run setup-all` | After `git pull`: install tools and packages, start the containers and run the dev servers |
| `mise run up` / `mise run down` | Start or stop the containers (data is kept). Uses Podman if installed, otherwise Docker. |
| `mise run reset` | Delete all data (both databases, Synapse's accounts and rooms) and start the containers fresh. Asks first. |
| `mise run dev` | Run the Go server and the web app together |
| `mise run design` | Open the design board (colors, type, radius and every component, light and dark) on :5174. Needs no server. Add a sample to `web/src/design/Board.svelte` when you add a component. |
| `mise run test` | Run the server's and the web app's tests (`test:server`, `test:web`) |
| `mise run test:e2e` | Run the end-to-end tests (`web/e2e`): register, create an event, invite someone who joins, edit the event, RSVP, use a pinned bring list, find a time everyone is free. Needs `mise run up`; runs its own server and app, so it works next to `mise run dev`. |
| `mise run test:e2e:ui` | The same tests in Playwright's UI mode: run each one and step through it, with a snapshot of the page at every action |
| `mise run check` | Check the Go and Svelte code: mistakes, formatting, and Tailwind classes against the design system |
| `mise run build` | Build `server/hyggr` and `web/dist` |
| `mise run db:new <name>` | Create the next numbered migration in `server/internal/store/migrations/` |
| `mise run db:status` / `db:up` / `db:down` | Show, apply or roll back migrations with [goose](https://github.com/pressly/goose). The server applies pending ones on startup anyway. |

## Claude Code

`.mcp.json` adds the [Playwright MCP server](https://github.com/microsoft/playwright-mcp), so Claude Code can open the app in a browser, click through it and take screenshots. Claude Code asks once whether to enable it. Then download its browser:

```sh
mise run setup:playwright
```

Screenshots end up in `.playwright-mcp/` (ignored by git).

## Where things are

```
compose.yml               containers for development
postgres/init.sql         makes the "synapse" database next to "hyggr"
synapse/homeserver.yaml   Synapse's settings, shared by development and production
synapse/dev.yaml          Synapse's development-only settings
mise.toml                 tool versions and commands

server/
  cmd/hyggr/main.go       starts the server
  internal/config/        settings from environment variables
  internal/api/           the /api routes
  internal/matrix/        talking to Synapse: accounts and the bot that creates event rooms
  internal/push/          the push gateway: Synapse posts notifications, it sends them as Web Push

web/
  vite.config.ts          dev server and forwarding to /api, /_matrix and /_synapse/client
  src/main.ts             puts App.svelte on the page
  src/App.svelte          the top of the app
  src/pages/Home.svelte   the start page
  src/lib/api.ts          calls to the Go server
  public/push-sw.js       shows push notifications (added to the service worker)
```

## Adding an API route

1. Add a handler in `server/internal/api/api.go` and register it in `New`, for example `s.mux.HandleFunc("GET /api/events/{id}", s.event)`.
2. Add a matching function to `web/src/lib/api.ts`.
3. Call it from a page.

## Hosting

`compose.prod.yml` runs a real instance: Caddy (HTTPS and the built web app) in front of the Go server and Synapse, with PostgreSQL behind them. Only Caddy's ports 80 and 443 are open.

You need a server with Docker or Podman, a domain whose DNS record points at it, and ports 80 and 443 reachable from the internet (Caddy uses them to get the HTTPS certificate).

```sh
cp .env.example .env    # then fill it in: the domain and two secrets (openssl rand -hex 32)
docker compose -f compose.prod.yml up -d --build
```

To update: `git pull`, then the same `up` command again. Logs: `docker compose -f compose.prod.yml logs -f`.

- **Choose the Matrix server name carefully.** It is part of every user and room ID, and changing it later means deleting all of Synapse's data. It defaults to the domain; set `HYGGR_SERVER_NAME` in `.env` for another one (that domain must then serve `/.well-known/matrix/*` pointing here).
- **Back up** the `postgres-data` volume (or `pg_dump` both databases, `hyggr` and `synapse`) and the `synapse-data` volume, which holds Synapse's signing key and uploaded media.
- **Federation** with other Matrix servers works over port 443: Synapse serves `/.well-known/matrix/server`.
- Synapse's admin API (`/_synapse`) isn't reachable from outside; only the Go server uses it.
- **Push notifications:** Synapse posts them to the Go server's push gateway at `https://<domain>/_matrix/push/v1/notify`, so the server must be able to reach its own domain. Synapse refuses private addresses, so a domain that points at one (a LAN or tailnet address) needs `HYGGR_PUSH_GATEWAY_URL` and Synapse's `ip_range_whitelist`.

| File | What |
|---|---|
| `compose.prod.yml` | the production containers |
| `.env.example` | the settings a host fills in (copy to `.env`) |
| `Dockerfile` | builds the Go server image and the Caddy image with the web app |
| `caddy/site.caddy` | routes `/api` and the push gateway to the Go server, `/_matrix` and `/_synapse/client` to Synapse, the rest to the web app (`caddy/Caddyfile` wraps it in the domain) |
| `synapse/prod.yaml` | Synapse's production-only settings, on top of `synapse/homeserver.yaml`; `synapse/start-prod.sh` adds the server name and address from `.env` |

### On NixOS

`flake.nix` also has a NixOS module that runs the same instance without containers: the Go server and Synapse as systemd services on the host's PostgreSQL, and the site for Caddy. It uses `synapse/homeserver.yaml`, `synapse/prod.yaml` and `caddy/site.caddy` as they are, so changes there reach it on their own.

```nix
# flake.nix inputs:  hyggr.url = "github:Hyggr/Hyggr";
imports = [ inputs.hyggr.nixosModules.default ];
services.hyggr = {
  enable = true;
  domain = "hyggr.example.org";
  sharedSecretFile = "/run/agenix/hyggr-shared-secret";   # openssl rand -hex 32
};
```

With `autoDeploy.enable = true` (and, while the repository is private, `autoDeploy.tokenFile`: a token that can read its Contents and Actions), the instance deploys every commit on `main` whose CI passed, a few minutes after it lands: it builds it into a Nix profile, restarts the server, and rolls back if it doesn't come up. No system rebuild; see `nix/deploy.sh`.

**You don't need Nix to work on Hyggr.** CI (`.github/workflows/nix.yml`) updates the dependency hashes in `nix/hashes.json` after a merge and tests the module in a VM. The one thing to keep in mind: a new server setting without a default in `server/internal/config/config.go` must also be set in `nix/module.nix` (CI's VM test fails until it is). Settings for one instance only can go in its `systemd.services.hyggr.environment`.

## Server settings

The server reads these environment variables. The defaults work with `compose.yml`.

| Variable | Default |
|---|---|
| `HYGGR_ADDR` | `127.0.0.1:3000` |
| `HYGGR_SERVER_NAME` | `localhost` |
| `HYGGR_PUBLIC_URL` | `http://localhost:5173` |
| `HYGGR_HOMESERVER_URL` | `http://127.0.0.1:8008` |
| `HYGGR_DATABASE_URL` | `postgres://hyggr:hyggr@127.0.0.1:5432/hyggr?sslmode=disable` |
| `HYGGR_SHARED_SECRET` | `hyggr-dev-secret` (must match `registration_shared_secret` in `synapse/dev.yaml`) |
| `HYGGR_BOT_USERNAME` | `hyggrbot` |
| `HYGGR_PUSH_GATEWAY_URL` | `HYGGR_PUBLIC_URL` + `/_matrix/push/v1/notify`: where Synapse posts push notifications |
| `HYGGR_PUSH_GATEWAY_ADDR` | none; an extra address serving only the push gateway (`mise run dev:server` uses `0.0.0.0:3001`, for Synapse in its container) |
