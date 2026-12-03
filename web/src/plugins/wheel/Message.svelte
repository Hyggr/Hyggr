<script lang="ts" module>
	/** Spins already shown on this page (by message or follow-up ID), so each spins only once. */
	const spun = new Set<string>();
</script>

<script lang="ts">
	import Button from '../../components/button.svelte';
	import SpinWheel, { randomSpin, type WheelSpin } from '../../components/spinWheel.svelte';
	import type { MessageProps } from '../types.ts';
	import { END_TYPE, SPIN_TYPE, toWheel, wheelState } from './wheel.ts';

	/**
	 * A wheel in the chat, at its newest spin. A spin turns once for those who
	 * are here when it arrives; anyone opening the event later sees the result.
	 * Replay only animates it again here. Anyone can spin it again, until
	 * whoever posted it ends it.
	 */
	let { message, arrivedLive, send }: MessageProps = $props();

	const wheel = $derived(toWheel(message.custom?.content));
	const wheelNow = $derived(
		wheel && wheelState(wheel, message.custom?.related ?? [], message.senderId)
	);

	// The spin on show, and whether it turns. Decided once per spin, when it's on
	// the server: its local copy is swapped for the server's, which would
	// otherwise spin it twice.
	let shown: { id: string; spin: WheelSpin; play: boolean } | null = $state(null);
	$effect(() => {
		if (!wheelNow || message.state !== 'sent') return;
		const last = wheelNow.last;
		if (last?.state === 'sending') return;
		const id = last?.id ?? message.id;
		if (shown?.id === id) return;
		const arrived = arrivedLive(last?.localTs ?? message.localTs);
		shown = { id, spin: wheelNow.spins.at(-1)!, play: arrived && !spun.has(id) };
		spun.add(id);
	});

	let busy = $state(false);
	async function act(type: string, content: Record<string, unknown>) {
		if (!send || busy) return;
		busy = true;
		await send(type, content).catch(() => {
			// Shown on the event page.
		});
		busy = false;
	}
</script>

{#if !wheel || !wheelNow}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else if !shown && message.state !== 'failed'}
	<!-- Also for the one render between 'sent' and the effect above deciding: the
	     wheel reads play only when it appears. -->
	<p class="text-body-sm text-secondary">Spinning…</p>
{:else}
	<div class="flex flex-col gap-2">
		<!-- A new spin is a new wheel, so it can turn as it appears. Not sent (failed):
		     drawn at its result, next to the chat's "Tap to retry". -->
		{#key shown?.id}
			<SpinWheel
				options={wheel.options}
				spin={shown?.spin ?? wheel.spin}
				play={shown?.play ?? false}
				title={wheel.question || 'Spin the wheel'}
				subtitle={wheelNow.spins.length > 1 ? `Spun ${wheelNow.spins.length} times` : ''}
			/>
		{/key}
		{#if wheelNow.ended}
			<p class="text-center text-body-sm text-secondary">The wheel has ended.</p>
		{:else if send}
			<div class="flex justify-center gap-3">
				<Button
					variant="secondary"
					size="small"
					name="Spin again"
					disabled={busy}
					onClick={() => act(SPIN_TYPE, { spin: randomSpin(wheel.options.length) })}
				/>
				{#if message.own}
					<Button
						variant="mutedLink"
						name="End wheel"
						disabled={busy}
						onClick={() => act(END_TYPE, {})}
					/>
				{/if}
			</div>
		{/if}
	</div>
{/if}
