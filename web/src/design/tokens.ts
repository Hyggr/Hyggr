// Reads the tokens (colors, type, radius) straight from app.css, so the board
// shows new or changed tokens without being edited.
import css from '../app.css?raw';

export interface PaletteColor {
	/** e.g. "fjord-500", used as bg-fjord-500. */
	name: string;
	value: string;
}

export interface SemanticColor {
	/** e.g. "accent-primary", used as bg-accent-primary, text-accent-primary, ... */
	name: string;
	/** The heading comment above it in app.css, e.g. "Surfaces". */
	group: string;
	/** The palette colors it uses in each theme, e.g. "fjord-500". */
	light: string;
	dark: string;
}

export interface TextStyle {
	/** e.g. "label-sm", used as text-label-sm. */
	name: string;
	/** The heading comment above it in app.css, e.g. "Labels (Nunito Bold): ...". */
	group: string;
	/** The comment after it, e.g. "14/18: badges, small buttons, links". */
	note: string;
	/** Headings use font-display (Fraunces), the rest font-sans. */
	heading: boolean;
}

export interface Radius {
	/** e.g. "md", used as rounded-md. */
	name: string;
	value: string;
	note: string;
}

const TOKEN = /^\s*--color-([\w-]+):\s*(.+?);/;
// --text-<name>: <size>; /* note */  (but not --text-<name>--line-height etc.)
const TEXT = /^\s*--text-((?:(?!--)[\w-])+):\s*[^;]+;\s*(?:\/\*\s*(.+?)\s*\*\/)?/;
const RADIUS = /^\s*--radius-([\w-]+):\s*([^;]+);\s*(?:\/\*\s*(.+?)\s*\*\/)?/;
const COMMENT = /^\s*\/\*\s*(.+?)\s*\*\/\s*$/;
const LIGHT_DARK = /light-dark\(\s*var\(--color-([\w-]+)\)\s*,\s*var\(--color-([\w-]+)\)\s*\)/;

export const palette: PaletteColor[] = [];
export const semantic: SemanticColor[] = [];
export const textStyles: TextStyle[] = [];
export const radii: Radius[] = [];

let group = '';
// Only the @theme blocks: the palette experiments ([data-palette=...]) repeat the tokens.
let inTheme = false;
for (const line of css.split('\n')) {
	if (line.startsWith('@theme')) inTheme = true;
	else if (line.startsWith('}')) inTheme = false;
	if (!inTheme) continue;
	const comment = line.match(COMMENT);
	if (comment) group = comment[1];
	const text = line.match(TEXT);
	if (text) {
		const [, name, note = ''] = text;
		textStyles.push({ name, group, note, heading: group.startsWith('Headings') });
	}
	const radius = line.match(RADIUS);
	if (radius) radii.push({ name: radius[1], value: radius[2], note: radius[3] ?? '' });
	const token = line.match(TOKEN);
	if (!token) continue;
	const [, name, value] = token;
	const ld = value.match(LIGHT_DARK);
	if (ld) semantic.push({ name, group, light: ld[1], dark: ld[2] });
	else palette.push({ name, value });
}

/** The palette grouped by hue (sand, clay, ...) in the order of app.css. */
export const hues: { hue: string; colors: PaletteColor[] }[] = [];
for (const c of palette) {
	const hue = c.name.replace(/-\d+$/, '');
	let h = hues.find((x) => x.hue === hue);
	if (!h) hues.push((h = { hue, colors: [] }));
	h.colors.push(c);
}

/** The semantic tokens grouped by their heading comment. */
export const groups: { group: string; colors: SemanticColor[] }[] = [];
for (const c of semantic) {
	let g = groups.find((x) => x.group === c.group);
	if (!g) groups.push((g = { group: c.group, colors: [] }));
	g.colors.push(c);
}

/** The hex value of a palette color, e.g. "#3e6a9e". */
export const hex = (name: string) => palette.find((c) => c.name === name)?.value ?? '';
