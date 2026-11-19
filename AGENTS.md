The application is mobile first. So make sure the UI looks good on a mobile if the changes effect the UI.

## Design system

The tokens live in `web/src/app.css` and match the Figma file [Hyggr Design](https://www.figma.com/design/ihKlbo4qSAndXcvbsVQnyc/Hyggr-Design) (its color variables and `Hyggr/...` text styles). Tailwind's own colors, text sizes, fonts, weights and radii are removed, so only these exist:

- Colors: the semantic ones (`bg-surface`, `text-secondary`, `border-default`, `bg-accent-primary`, `text-going`, ...), never the raw palette (`fjord-500`) or `bg-[#...]`.
- Type: one class per Figma text style, which sets size, line height and weight: `text-display`, `text-h1`-`text-h3` (Fraunces), `text-body-lg`, `text-body`, `text-body-sm`, `text-label`, `text-label-sm`, `text-caption` (Nunito). Don't add `font-bold` to them; `h1`-`h3` get Fraunces by themselves, other elements add `font-display`.
- Radius: `rounded-md` (10px) for nearly everything, `rounded-sm` (4px) for tiny controls, `rounded-full` for pills and circles.
- Reuse the components in `web/src/components/` (Button, Title, InputField, ...) instead of restyling a `<button>` or `<input>` in a page.

`pnpm lint` (also in CI) reports classes that don't exist (e.g. `text-2xl`, `rounded-xl`, typos), the raw palette, and one-off colors, radii and font sizes. A new token goes in `app.css` and in Figma together.

## Design board

`mise run design` opens the design board (`web/design.html`, code in `web/src/design/`): the colors, type and every component in the light and the dark theme. Colors are read from `web/src/app.css` by themselves, but components are not:

- When you add a component to `web/src/components/`, add a sample of it to `web/src/design/Board.svelte` (and its name to `SHOWN`) in the same change. Show its main states, e.g. disabled, empty, or with and without optional props.
- When you change a component's props or add a state, update its sample.
- Use the board to check UI changes in both themes, at phone width too.
