# Testing and CI

- **Server tests run against a fake Synapse; database tests are separate** because they need the containers. *2026-11-16 to 2026-11-19, PRs #75, #76.*
- **End-to-end tests (Playwright) only for the critical user flows**, run against the real stack at phone size: register, create an event, invite and join, edit, RSVP. Avoid overly specific e2e tests. *2026-11-26, PR #148; 2026-11-29, AGENTS.md.*
- **CI runs the same mise tasks as local development, with tool versions from mise.toml.** Why: CI's own versions had drifted from local ones. CI also runs on pushes to main, since main can't be protected on our GitHub plan. *2026-11-19, PRs #123, #124.*
