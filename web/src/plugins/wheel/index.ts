import ArrowCycle from '@iconify-svelte/akar-icons/arrow-cycle';
import type { Plugin } from '../types.ts';
import Create from './Create.svelte';
import Message from './Message.svelte';
import { WHEEL_MSGTYPE } from './wheel.ts';

/** Spin the wheel: post a wheel of options in the chat; it picks one, the same for everyone. */
export default {
	id: 'wheel',
	name: 'Spin the wheel',
	description: "Can't decide? Post a wheel of options and let it pick one",
	icon: ArrowCycle,
	msgtype: WHEEL_MSGTYPE,
	Create,
	Message
} satisfies Plugin;
