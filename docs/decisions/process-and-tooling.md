# Process and tooling

- **mise for tool versions and tasks; Podman or Docker for containers.** The tasks also work on Windows. *2026-10-20; 2026-11-24, PR #135.*
- **Claude Code can drive the app in a browser through the Playwright MCP server**, so it checks UI changes itself rather than only type-checking. *2026-11-18, PR #119.*
- **Important decisions are recorded in `docs/decisions/`, one file per area, to reduce merge conflicts.** *2026-11-29, AGENTS.md.*
- **A NixOS module (flake.nix, nix/) next to the compose setup, kept in sync by CI.** It reuses `synapse/*.yaml` and `caddy/site.caddy`; CI updates `nix/hashes.json` after merges and runs a VM test. Why: the hosting server runs NixOS, and nobody else should need Nix. *2026-11-29.*
- **The NixOS instance deploys every commit on main whose CI passed (autoDeploy).** A timer on the server builds it into a Nix profile and rolls back if the server doesn't come up. Why: merges should reach the hosted instance without anyone deploying by hand; releases-only was the alternative. *2026-11-29.*
