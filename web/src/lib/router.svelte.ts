// Minimal client-side router: tracks the current path and lets pages navigate
// without a full page reload.

export const route = $state({ path: window.location.pathname });

window.addEventListener('popstate', () => {
	route.path = window.location.pathname;
});

export function navigate(path: string) {
	if (path === route.path) return;
	history.pushState({}, '', path);
	route.path = path;
}
