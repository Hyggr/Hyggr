# Decisions

Design, architecture and process decisions made by the group, kept for the report. Newest entries go at the bottom of their section.

Each entry: **what was decided**, **why** (only the reason that was actually given; otherwise "reason not recorded"), alternatives that were rejected if any, and the date and source (PR, issue or meeting). If a decision is reversed, keep the old entry and add the new one, saying why it changed.

## Stack and architecture

- **Three parts: a Svelte 5 + Vite web app, a Go server, and Synapse as the Matrix homeserver.** In development Vite forwards `/api` to Go and `/_matrix` to Synapse so the browser talks to one address; in production Caddy will do the same. Reason not recorded. *2026-10-20, initial scaffolding.*
- **The Go server uses only the standard library** (later adding pgx and goose). Reason not recorded. *2026-10-20, README.*
- **One PostgreSQL server with two databases: `hyggr` (ours) and `synapse`.** Reason not recorded. *2026-10-20, compose.yml.*
- **The Go server only does the Matrix steps the browser can't; the browser talks to Synapse directly for everything else.** The server registers accounts through Synapse's shared-secret admin API and runs a bot user (`@hyggrbot`) that creates event rooms and invites people. Why: follows the architecture in the report (§7). The server's in-memory event endpoints were removed because the client edits room state through Matrix. *2026-11-16, PR #75, issue #74.*
- **Open sign-up on Synapse is disabled; only the Go server creates accounts.** *2026-11-16, PR #75.*
- **The web app is a Matrix client (matrix-js-sdk).** It only lists rooms that have a `hyggr.event` state event, and Synapse includes `hyggr.event` in invite pre-join state so event invites can be told apart. *2026-11-17, PR #77.*
- **Only signed-in users can create events, on their own account.** The organiser is a participant by default, so a signed-in user doesn't get a new account per event. Limitation: only accounts on our own homeserver; other homeservers would need OpenID. *2026-11-17 to 2026-11-26, PRs #77, #122, #140.*
- **Long-term principle: one Matrix user per person across all events.** Called "the agreed Matrix architecture" in issue #142 (still open). *2026-11-26, issue #142.*

## Events as Matrix rooms

- **Each event is a private Matrix room (room version 12, Matrix guest access off).** Event details go in a custom `hyggr.event` state event and RSVPs in `hyggr.rsvp` state keyed by user. Power levels: the creator is 100, organisers 50 (edit details, invite, kick, pin), everyone else 0. The room version is pinned rather than following the homeserver default. Room state is not end-to-end encrypted, so the homeserver can read event details (report §7). *2026-11-16, PR #75.*
- **End-to-end encryption is optional per event and chosen at creation**, because Matrix can't turn it off later. New members can't read chat from before they joined. *2026-11-16 to 2026-11-24, PRs #75, #125.*
- **Pinning uses Matrix's own `m.room.pinned_events` and is limited to organisers.** Why: Synapse then rejects pins from guests even if they use another client, and the UI reads the same power levels. *2026-11-18, PR #114.*

## Our database vs. Synapse

- **The Hyggr database only stores what Matrix can't hold: invite tokens and account recovery by email.** Events, chat, polls, RSVPs and accounts stay in Synapse. Why: the frontend talks to Synapse directly, so there is no need to model the same data again in our database (report §7). *2026-11-10 issue #67; implemented 2026-11-19, PR #76.*
- **Invite tokens are stored only in the Hyggr database, not also in room state.** Changed after review. *2026-11-24, PR #122.*
- **Migrations are numbered SQL files run with goose; the server applies pending ones on startup.** Reason for goose not recorded. *2026-11-19, PR #76.*

## Invites, guests and participants

- **One invite link per event, created by the server.** Only members who have joined can see the link. The invitation page gets the event details through the bot, because the person with the link usually isn't in the room yet. *2026-11-24, PR #122.*
- **Guests via a participant list.** The organiser adds names, and the server creates an account per name. Whoever opens the invite link picks their name and gets a fresh login on a new device. Why: the link is all they need, since organisers only share it with people they trust. Each device gets its own login so it has its own encryption keys. *2026-11-26, PR #140.*
- **Guest passwords are derived from the shared secret; access tokens are not stored.** Trade-off: changing the secret locks out every guest. *2026-11-26, PR #140.*
- **Readable guest IDs, with Danish letters transliterated** (e.g. "Søren" → `@soeren-3f9a`). *2026-11-16, PR #75.*
- Known limitation: in an encrypted event you can only join with a guest account, not your own. Revisions are proposed in issues #141, #142 and #144 but not decided.

## Chat features and plugins

- **Polls are standard Matrix polls (`m.poll.*`).** Why: Element shows them too, and they're end-to-end encrypted in encrypted events. One answer per person; multi-answer polls are deferred because Element counts only the first answer. *2026-11-24, PR #133.*
- **A "+" menu next to the message box**, like in the prototype. *2026-11-24, PR #133.*
- **Plugins are a kind of chat message (a custom msgtype) posted from the + menu**, behind a shared interface and a registry in `web/src/plugins/`. Other clients like Element get a text fallback. The first plugin is Spin the wheel: the phone that posts decides the result, and everyone sees the same animation. *2026-11-26, PR #139, issue #87.*
- **Plugins are always on.** At first they could be switched on per event and per server instance (#139); the toggles were removed the same day. Why: to simplify the UX, so the organiser doesn't have to decide which plugins to use. *2026-11-26, PR #146.*
- **Plugin follow-up actions (e.g. claiming a bring-list item) are their own events, linked with an `m.reference` relation**, the same pattern Matrix poll votes use. Every client computes the plugin's state from all events by fixed rules, since anyone can send any event. *2026-11-26, PR #146.*
- **Bring list:** the first claim on a free item wins, and only the person bringing an item can take it back. Participants can add and remove items. *2026-11-26 to 2026-11-28, PRs #146, #156.*
- **Pinned messages get their own tab next to the chat**, replacing the earlier pinned-messages sheet (#118). Why: pinned polls and plugins only showed their text in the sheet, so you had to jump to them to use them. *2026-11-27, PR #155.*
- **"When are you free?" (doodle) plugin:** participants mark free days or times, and organisers can turn a result into the event's date. *2026-11-29, PR #157, issue #92.*

## UI and design

- **Mobile first.** UI changes are checked at phone width. Reason not recorded. *AGENTS.md; issue #108.*
- **Design tokens come from the Figma file and are enforced by lint.** `web/src/app.css` mirrors Hyggr Design in Figma, Tailwind's default palette and sizes are removed, and the check fails on unknown classes and one-off values. *2026-11-19, PR #121.*
- **A design board shows every component in light and dark**, and a component's sample is updated in the same change as the component. *2026-11-18, PR #120.*

## Testing and CI

- **Server tests run against a fake Synapse; database tests are separate** because they need the containers. *2026-11-16 to 2026-11-19, PRs #75, #76.*
- **End-to-end tests (Playwright) only for the critical user flows**, run against the real stack at phone size: register, create an event, invite and join, edit, RSVP. Avoid overly specific e2e tests. *2026-11-26, PR #148; 2026-11-29, AGENTS.md.*
- **CI runs the same mise tasks as local development, with tool versions from mise.toml.** Why: CI's own versions had drifted from local ones. CI also runs on pushes to main, since main can't be protected on our GitHub plan. *2026-11-19, PRs #123, #124.*

## Process and tooling

- **mise for tool versions and tasks; Podman or Docker for containers.** The tasks also work on Windows. *2026-10-20; 2026-11-24, PR #135.*
- **Claude Code can drive the app in a browser through the Playwright MCP server**, so it checks UI changes itself rather than only type-checking. *2026-11-18, PR #119.*
- **Important decisions are recorded in this file.** *2026-11-29, AGENTS.md.*
