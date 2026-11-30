// Every built-in plugin, in the order the + menu lists them. All are offered
// in every event.
// Add new ones here.

import type { Plugin } from './types.ts';
import availability from './availability/index.ts';
import bringlist from './bringlist/index.ts';
import wheel from './wheel/index.ts';

export const PLUGINS: Plugin[] = [wheel, bringlist, availability];

/** The plugin whose messages have this msgtype, if any. */
export const pluginForMsgtype = (msgtype: string) => PLUGINS.find((p) => p.msgtype === msgtype);
