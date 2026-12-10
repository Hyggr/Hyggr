# Stack and architecture

- **Three parts: a Svelte 5 + Vite web app, a Go server, and Synapse as the Matrix homeserver.** In development Vite forwards `/api` to Go and `/_matrix` to Synapse so the browser talks to one address; in production Caddy will do the same. Reason not recorded. *2026-10-20, initial scaffolding.*
- **The Go server uses only the standard library** (later adding pgx and goose). Reason not recorded. *2026-10-20, README.*
- **One PostgreSQL server with two databases: `hyggr` (ours) and `synapse`.** Reason not recorded. *2026-10-20, compose.yml.*
- **The Go server only does the Matrix steps the browser can't; the browser talks to Synapse directly for everything else.** The server registers accounts through Synapse's shared-secret admin API and runs a bot user (`@hyggrbot`) that creates event rooms and invites people. Why: follows the architecture the group designed. The server's in-memory event endpoints were removed because the client edits room state through Matrix. *2026-11-16, PR #75, issue #74.*
- **Open sign-up on Synapse is disabled; only the Go server creates accounts.** *2026-11-16, PR #75.*
- **The web app is a Matrix client (matrix-js-sdk).** It only lists rooms that have a `hyggr.event` state event, and Synapse includes `hyggr.event` in invite pre-join state so event invites can be told apart. *2026-11-17, PR #77.*
- **Only signed-in users can create events, on their own account.** The organiser is a participant by default, so a signed-in user doesn't get a new account per event. Limitation: only accounts on our own homeserver; other homeservers would need OpenID. *2026-11-17 to 2026-11-26, PRs #77, #122, #140.*
- **Long-term principle: one Matrix user per person across all events.** Called "the agreed Matrix architecture" in issue #142 (still open). *2026-11-26, issue #142.*
- **The Go server may use libraries; "standard library only" is not a rule.** This replaces the entry "The Go server uses only the standard library", which the README stated as a fact ("so far") rather than a policy. The push gateway uses `webpush-go`. Reason not recorded. *2026-12-10, issue #116.*
