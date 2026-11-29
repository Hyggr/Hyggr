The application is mobile first. So make sure the UI looks good on a mobile if the changes effect the UI.

## Design system

The design tokens (colors, type, radius) are in `web/src/app.css`, which mirrors the Figma file [Hyggr Design](https://www.figma.com/design/ihKlbo4qSAndXcvbsVQnyc/Hyggr-Design). Read it before styling anything, and change a token in both places together. Tailwind's own defaults are removed, so only the tokens defined there exist.

- Use the tokens as they are, not the raw palette or one-off values (`bg-[#...]`, `rounded-[...]`, `text-[...]`).
- Reuse the components in `web/src/components/` instead of restyling a `<button>` or `<input>` in a page.

`mise run check` (also in CI) checks this: it reports classes that don't exist, the raw palette and one-off values.

## Design board

`mise run design` opens the design board (`web/design.html`, code in `web/src/design/`): the colors, type and every component in the light and the dark theme. Colors are read from `web/src/app.css` by themselves, but components are not:

- When you add a component to `web/src/components/`, add a sample of it to `web/src/design/Board.svelte` (and its name to `SHOWN`) in the same change. Show its main states, e.g. disabled, empty, or with and without optional props.
- When you change a component's props or add a state, update its sample.
- Use the board to check UI changes in both themes, at phone width too.


## Code and Comments
- Don't make comments that will go stale quickly. Which means don't reference specifics unless necessary.
- Comments should not restate easily readable code.

## Testing
- Don't make overly specific e2e tests. Reserve it for critical paths.
- Run tests with `mise run check` before opening a PR
