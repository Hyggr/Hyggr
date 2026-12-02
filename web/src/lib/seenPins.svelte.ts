// Which of an event's pins you've seen on this device, for the dot that shows
// new ones. Kept per event, so it stays after reloading.

export class SeenPins {
	#key: string;
	ids = $state<string[]>([]);

	constructor(roomId: string) {
		this.#key = `hyggr:seen-pins:${roomId}`;
		try {
			const ids: unknown = JSON.parse(localStorage.getItem(this.#key) ?? '[]');
			if (Array.isArray(ids)) this.ids = ids.filter((id) => typeof id === 'string');
		} catch {
			// No storage (e.g. a private window): every pin counts as new.
		}
	}

	/** Whether any of these pins is new to you. */
	hasNew(pinned: { id: string }[]): boolean {
		return pinned.some((m) => !this.ids.includes(m.id));
	}

	/** Remembers exactly these pins as seen. */
	set(ids: string[]) {
		this.ids = ids;
		try {
			localStorage.setItem(this.#key, JSON.stringify(ids));
		} catch {
			// No storage: only remembered until the page closes.
		}
	}
}
