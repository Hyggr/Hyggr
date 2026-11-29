# Events as Matrix rooms

- **Each event is a private Matrix room (room version 12, Matrix guest access off).** Event details go in a custom `hyggr.event` state event and RSVPs in `hyggr.rsvp` state keyed by user. Power levels: the creator is 100, organisers 50 (edit details, invite, kick, pin), everyone else 0. The room version is pinned rather than following the homeserver default. Room state is not end-to-end encrypted, so the homeserver can read event details. *2026-11-16, PR #75.*
- **End-to-end encryption is optional per event and chosen at creation**, because Matrix can't turn it off later. New members can't read chat from before they joined. *2026-11-16 to 2026-11-24, PRs #75, #125.*
- **Pinning uses Matrix's own `m.room.pinned_events` and is limited to organisers.** Why: Synapse then rejects pins from guests even if they use another client, and the UI reads the same power levels. *2026-11-18, PR #114.*
