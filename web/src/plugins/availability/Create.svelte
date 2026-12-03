<script lang="ts">
	import Sheet from '../../components/sheet.svelte';
	import type { CreateProps } from '../types.ts';
	import {
		datesBetween,
		DEFAULT_WINDOW,
		postAvailability,
		type Availability,
		type FormInput
	} from './availability.ts';
	import Form from './Form.svelte';
	import { toDateField } from '../../lib/format.ts';

	/** The sheet for asking when people are free. */
	let { roomId, onSend }: CreateProps = $props();

	let sheet = $state<Sheet>();
	let sending = $state(false);
	// Set by open(): a new object each time, so the form is made again from it.
	let initial = $state<FormInput>();

	/** Opens the sheet with the coming week picked. */
	export function open() {
		const today = new Date();
		const inAWeek = new Date(today);
		inAWeek.setDate(today.getDate() + 6);
		const week = datesBetween(toDateField(today), toDateField(inAWeek));
		initial = {
			title: '',
			kind: 'days',
			dates: typeof week === 'string' ? [] : week,
			...DEFAULT_WINDOW
		};
		sheet?.open();
	}

	async function send(av: Availability) {
		sending = true;
		try {
			onSend();
			await postAvailability(roomId, av);
			sheet?.close();
		} finally {
			sending = false;
		}
	}
</script>

<Sheet bind:this={sheet} title="When are you free?" busy={sending}>
	{#key initial}
		{#if initial}
			<Form
				{initial}
				submitName="Ask"
				busy={sending}
				onsubmit={send}
				oncancel={() => sheet?.close()}
			/>
		{/if}
	{/key}
</Sheet>
