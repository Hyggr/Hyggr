# Invites, guests and participants

- **One invite link per event, created by the server.** Only members who have joined can see the link. The invitation page gets the event details through the bot, because the person with the link usually isn't in the room yet. *2026-11-24, PR #122.*
- **Guests via a participant list.** The organiser adds names, and the server creates an account per name. Whoever opens the invite link picks their name and gets a fresh login on a new device. Why: the link is all they need, since organisers only share it with people they trust. Each device gets its own login so it has its own encryption keys. *2026-11-26, PR #140.*
- **Guest passwords are derived from the shared secret; access tokens are not stored.** Trade-off: changing the secret locks out every guest. *2026-11-26, PR #140.*
- **Readable guest IDs, with Danish letters transliterated** (e.g. "Søren" → `@soeren-3f9a`). *2026-11-16, PR #75.*
- Known limitation: in an encrypted event you can only join with a guest account, not your own. Revisions are proposed in issues #141, #142 and #144 but not decided.
