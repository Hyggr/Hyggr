<script lang="ts">
	import Sheet from '../../components/sheet.svelte';
	import type { CreateProps } from '../types.ts';
	import { postAvailability, type Availability, type FormInput } from './availability.ts';
	import Form from './Form.svelte';
	import { toDateField } from '../../lib/format.ts';

	/** The sheet for asking when people are free. */
	let { roomId, onSend }: CreateProps = $props();

	let sheet = $state<Sheet>();
	let sending = $state(false);
	// Set by open(): the form is made again each time, starting from this.
	let initial = $state<FormInput>();
	let opened = $state(0);

	/** Opens the sheet with the coming week picked. */
	export function open() {
		const week = Array.from({ length: 7 }, (_, i) => {
			const d = new Date();
			d.setDate(d.getDate() + i);
			return toDateField(d);
		});
		initial = {
			title: '',
			kind: 'days',
			dates: week,
			fromTime: '17:00',
			toTime: '22:00'
		};
		opened++;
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
	{#if initial}
		{#key opened}
			<Form
				{initial}
				submitName="Ask"
				busy={sending}
				onsubmit={send}
				oncancel={() => sheet?.close()}
			/>
		{/key}
	{/if}
</Sheet>
