# UI and design

- **Mobile first.** UI changes are checked at phone width. Reason not recorded. *AGENTS.md; issue #108.*
- **Design tokens come from the Figma file and are enforced by lint.** `web/src/app.css` mirrors Hyggr Design in Figma, Tailwind's default palette and sizes are removed, and the check fails on unknown classes and one-off values. *2026-11-19, PR #121.*
- **A design board shows every component in light and dark**, and a component's sample is updated in the same change as the component. *2026-11-18, PR #120.*
