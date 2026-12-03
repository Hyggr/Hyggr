<script lang="ts">
	import {
		participants,
		updateDetails,
		type ChatMessage,
		type EventRoom,
		type ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import { sendRelated } from '../lib/relations.ts';
	import { pluginForMsgtype } from '../plugins/registry.ts';

	/** A plugin's message, e.g. a wheel or a bring-list, in the chat or pinned. */
	let {
		roomId,
		room,
		message,
		openedAt,
		reportErrors
	}: {
		roomId: string;
		room: EventRoom;
		message: ChatMessage;
		/**
		 * When the chat opened, by this device's clock: what arrived after it
		 * arrived live (MessageProps.arrivedLive). Null where nothing does, e.g.
		 * in the pinned messages.
		 */
		openedAt: number | null;
		reportErrors: ReportErrors;
	} = $props();

	const plugin = $derived(message.custom && pluginForMsgtype(message.custom.msgtype));

	/**
	 * Runs a plugin's action, showing an error on the page if it fails and
	 * then rejecting, so the plugin knows too.
	 */
	async function reported(action: () => Promise<void>) {
		const run = action();
		await reportErrors(() => run);
		// Awaiting it again rethrows whatever it was rejected with.
		await run;
	}
</script>

{#if plugin}
	<plugin.Message
		{roomId}
		{message}
		event={{
			details: room.details,
			myUserId: room.myUserId,
			organizers: room.organizers,
			participants: participants(room)
		}}
		setDetails={room.canEdit
			? (changes) => reported(() => updateDetails(roomId, changes))
			: undefined}
		{reportErrors}
		send={message.state === 'sent'
			? (type, content) =>
					reported(() => sendRelated(roomId, message.id, plugin.msgtype, type, content))
			: undefined}
		arrivedLive={(localTs) => openedAt !== null && localTs > openedAt}
	/>
{/if}
