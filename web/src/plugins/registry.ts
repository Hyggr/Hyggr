// Every built-in plugin, in the order the toggles and the + menu list them.
// Add new ones here.

import type { Plugin } from './types.ts';
import bringlist from './bringlist/index.ts';
import wheel from './wheel/index.ts';

export const PLUGINS: Plugin[] = [wheel, bringlist];

/** The plugins an instance offers: all of them except the ones it turned off. */
export function availablePlugins(disabled: string[]): Plugin[] {
	return PLUGINS.filter((p) => !disabled.includes(p.id));
}

/** The plugin whose messages have this msgtype, if any. */
export const pluginForMsgtype = (msgtype: string) => PLUGINS.find((p) => p.msgtype === msgtype);
