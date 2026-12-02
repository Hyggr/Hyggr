# UI and design

- **Mobile first.** UI changes are checked at phone width. Reason not recorded. *AGENTS.md; issue #108.*
- **Design tokens come from the Figma file and are enforced by lint.** `web/src/app.css` mirrors Hyggr Design in Figma, Tailwind's default palette and sizes are removed, and the check fails on unknown classes and one-off values. *2026-11-19, PR #121.*
- **A design board shows every component in light and dark**, and a component's sample is updated in the same change as the component. *2026-11-18, PR #120.*
- **The event's summary and chat are two pages side by side.** Swipe between them or use the Event | Chat switcher at the top. Rejected: the chat as a bottom sheet over the summary, and the chat as its own page. Pinned messages stay in a tab inside the chat, which is now called Messages | Pinned. Reason not recorded. *2026-12-02.*
- **The event summary no longer expands and collapses.** It always shows the description and who's coming. Why: on its own page it has enough room to show everything. *2026-12-02.*
