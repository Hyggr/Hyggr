The application is mobile first. So make sure the UI looks good on a mobile if the changes effect the UI.

## Design board

`mise run design` opens the design board (`web/design.html`, code in `web/src/design/`): the colors, type and every component in the light and the dark theme. Colors are read from `web/src/app.css` by themselves, but components are not:

- When you add a component to `web/src/components/`, add a sample of it to `web/src/design/Board.svelte` (and its name to `SHOWN`) in the same change. Show its main states, e.g. disabled, empty, or with and without optional props.
- When you change a component's props or add a state, update its sample.
- Use the board to check UI changes in both themes, at phone width too.
