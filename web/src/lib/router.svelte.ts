// Minimal client-side router: tracks the current path and lets pages navigate
// without a full page reload.

export const route = $state({ path: window.location.pathname });

window.addEventListener('popstate', () => {
	route.path = window.location.pathname;
});

/** With `replace`, the current history entry is replaced, so Back skips it. */
export function navigate(path: string, { replace = false } = {}) {
	if (path === route.path) return;
	if (replace) history.replaceState({}, '', path);
	else history.pushState({}, '', path);
	route.path = path;
}
