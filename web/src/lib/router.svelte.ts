// Minimal client-side router: tracks the current path and lets pages navigate
// without a full page reload.

export const route = $state({ path: window.location.pathname });

// How many pages of this app are behind the current one in the browser's
// history. Kept in each history entry, so it is right after Back, Forward and
// reloads too. 0 means the app was opened here (a link, a new tab).
let depth: number = history.state?.depth ?? 0;

window.addEventListener('popstate', () => {
	route.path = window.location.pathname;
	depth = history.state?.depth ?? 0;
});

/**
 * With `replace`, the current history entry is replaced, so Back skips it.
 * `path` may have a query (`/join?token=…`); route.path is only the path.
 */
export function navigate(path: string, { replace = false } = {}) {
	if (path === window.location.pathname + window.location.search) return;
	if (replace) history.replaceState({ depth }, '', path);
	else history.pushState({ depth: ++depth }, '', path);
	route.path = window.location.pathname;
}

/**
 * Goes back to the page you came from, like the browser's Back button. If you
 * didn't come from a page of this app, goes to `fallback` instead, so Back
 * never leaves Hyggr.
 */
export function goBack(fallback: string) {
	if (depth > 0) history.back();
	else navigate(fallback, { replace: true });
}
