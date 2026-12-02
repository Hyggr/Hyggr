# Our database vs. Synapse

- **The Hyggr database only stores what Matrix can't hold: invite tokens and account recovery by email.** Events, chat, polls, RSVPs and accounts stay in Synapse. Why: the frontend talks to Synapse directly, so there is no need to model the same data again in our database. *2026-11-10 issue #67; implemented 2026-11-19, PR #76.*
- **Invite tokens are stored only in the Hyggr database, not also in room state.** Changed after review. *2026-11-24, PR #122.*
- **Migrations are numbered SQL files run with goose; the server applies pending ones on startup.** Reason for goose not recorded. *2026-11-19, PR #76.*
- **The `recovery` table is dropped: the Hyggr database no longer stores anything for account recovery.** This changes the first entry. Accounts are recovered through Synapse, which keeps the email addresses (see [accounts.md](accounts.md)). *2026-12-02, issue #129.*
