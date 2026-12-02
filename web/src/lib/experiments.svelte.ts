// Layouts and colors being tried out before the group picks one, switched on the
// Account page. Kept per device, like the theme.

import { syncBarColor } from './theme.svelte.ts';

export const PINNED_LAYOUTS = {
	popup: 'Pin button in the chat',
	event: 'On the event page',
	tab: 'Own tab'
} as const;

export type PinnedLayout = keyof typeof PINNED_LAYOUTS;

const STORAGE_KEY = 'hyggr:pinned-layout';

function isPinnedLayout(value: unknown): value is PinnedLayout {
	return typeof value === 'string' && Object.hasOwn(PINNED_LAYOUTS, value);
}

function initialPinnedLayout(): PinnedLayout {
	try {
		const saved = localStorage.getItem(STORAGE_KEY);
		if (isPinnedLayout(saved)) return saved;
	} catch {
		// Storage can be blocked (e.g. private mode).
	}
	return 'popup';
}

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
	pinnedLayout: initialPinnedLayout(),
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

export function setPinnedLayout(value: string) {
	if (!isPinnedLayout(value)) return;
	experiments.pinnedLayout = value;
	try {
		localStorage.setItem(STORAGE_KEY, value);
	} catch {
		// Not saved; the layout still applies for this visit.
	}
}
