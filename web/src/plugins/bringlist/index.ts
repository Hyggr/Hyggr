import Basket from '@iconify-svelte/akar-icons/basket';
import type { Plugin } from '../types.ts';
import { BRINGLIST_MSGTYPE } from './bringlist.ts';
import Create from './Create.svelte';
import Message from './Message.svelte';

/** Bring list: post what the event needs; people claim items so nothing is brought twice. */
export default {
	id: 'bringlist',
	name: 'Bring list',
	description: 'Post what to bring, and let people claim items so nothing is brought twice',
	icon: Basket,
	msgtype: BRINGLIST_MSGTYPE,
	Create,
	Message,
	followUps: true
} satisfies Plugin;
