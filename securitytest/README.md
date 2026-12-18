# Security and privacy tests

Tests that act as a stranger, a participant, a guest and someone with only the
invite link against the app running on this computer, and check the production
configs. They use Node's built-in test runner, so nothing extra is installed.
Run them against the local setup only.

1. Start the app: `mise run up`, then `mise run dev:server`.
2. Run the tests: `mise run securitytest`.
3. Afterwards, `mise run reset` deletes the users and events the tests made.

| File                     | What it checks                                                                                                               |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------- |
| `access-control.test.js` | Who may change or see an event: no login, a made-up token, a stranger, a participant, a guest; Synapse sign-up and admin API |
| `invites.test.js`        | What someone with only the invite link can see and do; whether links can be guessed or outlive the event                     |
| `input.test.js`          | Too big, malformed and hostile input; error answers that give away internals; HTML in the web app                            |
| `config.test.js`         | Security headers and routes in `caddy/site.caddy`, secrets in the production setup, CORS, the push gateway                   |

## Reading the results

- ✔ the app behaves securely.
- ✖ a failure: something that should be refused wasn't. Treat it as a bug.
- ⚠ (`todo`) a known weakness that the test proves is there, which the team has
  accepted or not fixed yet. The reason is next to it. These don't fail the run,
  so the run stays green until someone fixes one; then remove its `todo`.
- ℹ lines list what is visible without an account, for the privacy overview.
