import Calendar from '@iconify-svelte/akar-icons/calendar';
import type { Plugin } from '../types.ts';
import { AVAILABILITY_MSGTYPE, EDIT_TYPE } from './availability.ts';
import Create from './Create.svelte';
import Message from './Message.svelte';

/** When are you free: people mark the days or times they can make, and it shows when most can. */
export default {
	id: 'availability',
	name: 'When are you free?',
	icon: Calendar,
	msgtype: AVAILABILITY_MSGTYPE,
	Create,
	Message,
	followUps: true,
	notices: { [EDIT_TYPE]: 'changed the days and times' }
} satisfies Plugin;
