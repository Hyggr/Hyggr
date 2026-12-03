// Colors being tried out before the group picks one, switched on the
// Account page. Kept per device, like the theme.

import { syncBarColor } from './theme.svelte.ts';

/** The color palettes, by the data-palette value app.css styles. */
export const PALETTES = {
	warm: 'Current',
	blue: 'Original blue',
	rose: 'Brown-reddish'
} as const;

export type Palette = keyof typeof PALETTES;

const PALETTE_KEY = 'hyggr:palette';

function isPalette(value: unknown): value is Palette {
	return typeof value === 'string' && Object.hasOwn(PALETTES, value);
}

function initialPalette(): Palette {
	try {
		const saved = localStorage.getItem(PALETTE_KEY);
		if (isPalette(saved)) return saved;
	} catch {
		// Storage can be blocked (e.g. private mode).
	}
	return 'warm';
}

export const experiments = $state({
	palette: initialPalette()
});

function applyPalette(value: Palette) {
	document.documentElement.dataset.palette = value;
	syncBarColor();
}

applyPalette(experiments.palette);

export function setPalette(value: Palette) {
	experiments.palette = value;
	applyPalette(value);
	try {
		localStorage.setItem(PALETTE_KEY, value);
	} catch {
		// Not saved; the palette still applies for this visit.
	}
}
