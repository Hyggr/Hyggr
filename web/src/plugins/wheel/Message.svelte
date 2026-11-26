<script lang="ts" module>
	/** Wheels that already spun on this page, so they spin only once. */
	const spun = new Set<string>();
</script>

<script lang="ts">
	import SpinWheel from '../../components/spinWheel.svelte';
	import type { MessageProps } from '../types.ts';
	import { toWheel } from './wheel.ts';

	/**
	 * A wheel in the chat. It spins once for those who are here when it arrives;
	 * anyone opening the event later sees the result. Replay only animates it
	 * again here, and is gone when the wheel is turned off.
	 */
	let { message, active, live }: MessageProps = $props();

	const wheel = $derived(toWheel(message.custom?.content));

	// Decided once, when it's on the server: its local copy is swapped for the
	// server's, which would otherwise spin it twice.
	let play: boolean | null = $state(null);
	$effect(() => {
		if (play !== null || message.state !== 'sent') return;
		play = live && !spun.has(message.id);
		spun.add(message.id);
	});
</script>

{#if !wheel}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else if play === null && message.state !== 'failed'}
	<!-- Also for the one render between 'sent' and the effect above deciding: the
	     wheel reads play only when it appears. -->
	<p class="text-body-sm text-secondary">Spinning…</p>
{:else}
	<!-- Not sent (failed): drawn at its result, next to the chat's "Tap to retry". -->
	<SpinWheel
		options={wheel.options}
		spin={wheel.spin}
		play={play ?? false}
		showButton={active}
		title={wheel.question || 'Spin the wheel'}
		subtitle=""
	/>
{/if}
