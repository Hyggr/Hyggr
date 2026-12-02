// Layouts being tried out before the group picks one, switched on the Account
// page. Kept per device, like the theme.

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

export const experiments = $state({ pinnedLayout: initialPinnedLayout() });

export function setPinnedLayout(value: string) {
	if (!isPinnedLayout(value)) return;
	experiments.pinnedLayout = value;
	try {
		localStorage.setItem(STORAGE_KEY, value);
	} catch {
		// Not saved; the layout still applies for this visit.
	}
}
