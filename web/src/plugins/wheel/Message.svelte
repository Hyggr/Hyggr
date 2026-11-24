<script lang="ts" module>
	/** Wheels that already spun on this page, so they spin only once. */
	const spun = new Set<string>();
	/** When the page was opened, with a little room for the server's clock. */
	const OPENED = performance.timeOrigin - 2000;
</script>

<script lang="ts">
	import SpinWheel from '../../components/spinWheel.svelte';
	import type { MessageProps } from '../types.ts';
	import { toWheel } from './wheel.ts';

	/**
	 * A wheel in the chat. It spins once for those who are here when it arrives;
	 * anyone opening the event later sees the result. Replay only animates it
	 * again here.
	 */
	let { message }: MessageProps = $props();

	const wheel = $derived(toWheel(message.custom?.content));

	// Decided once, when it's on the server: its local copy is swapped for the
	// server's, which would otherwise spin it twice.
	let play: boolean | null = $state(null);
	$effect(() => {
		if (play !== null || message.state !== 'sent') return;
		play = message.ts > OPENED && !spun.has(message.id);
		spun.add(message.id);
	});
</script>

{#if !wheel}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else if play === null}
	<p class="text-body-sm text-secondary">Spinning…</p>
{:else}
	<SpinWheel
		options={wheel.options}
		spin={wheel.spin}
		{play}
		title={wheel.question || 'Spin the wheel'}
		subtitle=""
	/>
{/if}
