// Light/dark theme switching. The colors themselves live in app.css; this only
// sets <html data-theme="..."> and remembers the choice.

type Theme = 'light' | 'dark';

const STORAGE_KEY = 'theme';

function initialTheme(): Theme {
	try {
		const saved = localStorage.getItem(STORAGE_KEY);
		if (saved === 'light' || saved === 'dark') return saved;
	} catch {
		// Storage can be blocked (e.g. private mode); fall back to the system setting.
	}
	return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export const theme = $state({ current: initialTheme() });

function apply(value: Theme) {
	document.documentElement.dataset.theme = value;
	syncBarColor();
}

/**
 * Gives the browser's and phone's bars the canvas color, e.g. after the theme or
 * palette changed. Read once the importing modules have run: in development,
 * app.css only arrives with them.
 */
export function syncBarColor() {
	queueMicrotask(() => {
		document
			.querySelector('meta[name="theme-color"]')
			?.setAttribute('content', getComputedStyle(document.body).backgroundColor);
	});
}

apply(theme.current);

export function toggleTheme() {
	theme.current = theme.current === 'dark' ? 'light' : 'dark';
	apply(theme.current);
	try {
		localStorage.setItem(STORAGE_KEY, theme.current);
	} catch {
		// Not saved; the theme still applies for this visit.
	}
}
