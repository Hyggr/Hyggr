# Chat features and plugins

- **Polls are standard Matrix polls (`m.poll.*`).** Why: Element shows them too, and they're end-to-end encrypted in encrypted events. One answer per person; multi-answer polls are deferred because Element counts only the first answer. *2026-11-24, PR #133.*
- **A "+" menu next to the message box**, like in the prototype. *2026-11-24, PR #133.*
- **Plugins are a kind of chat message (a custom msgtype) posted from the + menu**, behind a shared interface and a registry in `web/src/plugins/`. Other clients like Element get a text fallback. The first plugin is Spin the wheel: the phone that posts decides the result, and everyone sees the same animation. *2026-11-26, PR #139, issue #87.*
- **Plugins are always on.** At first they could be switched on per event and per server instance (#139); the toggles were removed the same day. Why: to simplify the UX, so the organiser doesn't have to decide which plugins to use. *2026-11-26, PR #146.*
- **Plugin follow-up actions (e.g. claiming a bring-list item) are their own events, linked with an `m.reference` relation**, the same pattern Matrix poll votes use. Every client computes the plugin's state from all events by fixed rules, since anyone can send any event. *2026-11-26, PR #146.*
- **Bring list:** the first claim on a free item wins, and only the person bringing an item can take it back. Participants can add and remove items. *2026-11-26 to 2026-11-28, PRs #146, #156.*
- **Pinned messages get their own tab next to the chat**, replacing the earlier pinned-messages sheet (#118). Why: pinned polls and plugins only showed their text in the sheet, so you had to jump to them to use them. *2026-11-27, PR #155.*
- **"When are you free?" (doodle) plugin:** participants mark free days or times, and organisers can turn a result into the event's date. *2026-11-29, PR #157, issue #92.*
- **"When are you free?" is editable by who posted it and the organisers:** they can add or remove days and change the hours; answers stay on the days and times that remain. The kind (whole days or times) can't be changed after posting. Reason not recorded. *2026-12-03.*
- **"When are you free?" shows only the heat map**, not a list of the best times; tapping a day or time shows who can make it, and an organiser can make it the event's date from there. Reason not recorded. *2026-12-03.*
- **Times in "When are you free?" are picked as whole hours from dropdowns** (From 00–23, To 01–24) instead of a time field. Why: some devices let you pick any minute in the time field, which then gave an error. *2026-12-03.*
