import ArrowCycle from '@iconify-svelte/akar-icons/arrow-cycle';
import type { Plugin } from '../types.ts';
import Create from './Create.svelte';
import Message from './Message.svelte';
import { SPIN_TYPE, WHEEL_MSGTYPE } from './wheel.ts';

/**
 * Spin the wheel: post a wheel of options in the chat; it picks one, the same
 * for everyone. Anyone can spin it again until whoever posted it ends it.
 */
export default {
	id: 'wheel',
	name: 'Spin the wheel',
	icon: ArrowCycle,
	msgtype: WHEEL_MSGTYPE,
	Create,
	Message,
	followUps: true,
	notices: { [SPIN_TYPE]: 'spun the wheel' }
} satisfies Plugin;
