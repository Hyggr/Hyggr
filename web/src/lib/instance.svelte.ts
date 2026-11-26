// This instance's settings from the Hyggr server (/api/config), loaded once.

import { api } from './api.ts';

export const instance = $state<{
	/** Plugin IDs the instance has turned off. Null until loaded. */
	disabledPlugins: string[] | null;
}>({ disabledPlugins: null });

let loading: Promise<void> | null = null;

/** Loads the settings the first time it's called; later calls reuse that. */
export function loadInstance(): Promise<void> {
	loading ??= api
		.config()
		.then((config) => {
			instance.disabledPlugins = config.disabledPlugins ?? [];
		})
		.catch(() => {
			// The server couldn't be reached: don't hide any plugin because of it.
			instance.disabledPlugins = [];
			loading = null;
		});
	return loading;
}
