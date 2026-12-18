# Load and stress tests

[k6](https://grafana.com/docs/k6/latest/) scripts that load the app running on
this computer the way the web app does. Run them against the local setup only.

1. Start the app: `mise run up`, then `mise run dev:server`.
2. Run a test: `mise run loadtest <name>`. The summary is printed and also saved
   to `loadtest/results/<name>.json`.
3. Afterwards, `mise run reset` deletes the users and events the tests made.

| Name       | What it does                                                                                       |
| ---------- | -------------------------------------------------------------------------------------------------- |
| `smoke`    | One visitor, three times. Run it first to check the setup works.                                   |
| `baseline` | 100 users on `/api/health` and `/api/config`: the Go server alone, with no work behind the routes. |
| `load`     | 20 users at once (`USERS=50 mise run loadtest load` for more) going through a whole visit.         |
| `stress`   | Raises a whole visit from 25 to 200 users (`USERS=` sets the top) to find where it breaks.         |

A visit is what one person does: sign up (`POST /api/users`), create an event
(`POST /api/events`), join its room and send five messages (Synapse directly).
Each request is tagged with its route, so the summary shows the times per step.

## Reading the results

- `http_req_duration`: how long requests took. `p(95)` is the time 95% of
  requests were faster than, which says more than the average.
- `http_req_failed`: the share of requests that failed.
- `rate_limited`: requests Synapse refused (429) because of the limits in its
  config. That is Synapse protecting itself on purpose, not breaking, so it is
  counted apart from failures.
- `iterations`: how many whole visits were done, and per second.
- The thresholds (✓/✗) are the limits each test counts as still fine.

Synapse, PostgreSQL and the Go server all run on the same computer as k6, so
the numbers compare runs on one machine; they don't predict a server's.
