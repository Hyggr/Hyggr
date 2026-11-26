<script lang="ts">
	import Button from '../../components/button.svelte';
	import Title from '../../components/title.svelte';
	import type { MessageProps } from '../types.ts';
	import { claims, CLAIM_TYPE, toBringList } from './bringlist.ts';

	/**
	 * A bring-list in the chat: its items, who brings each, and buttons to
	 * claim a free item or take back your own. Without `send` (the plugin is
	 * off, or the list isn't sent yet) it only shows who brings what.
	 */
	let { message, send }: MessageProps = $props();

	const list = $derived(toBringList(message.custom?.content));
	const claimed = $derived(list ? claims(list, message.custom?.related ?? []) : new Map());

	// Items with a claim on its way, so a second tap doesn't send it twice.
	let busy = $state<number[]>([]);

	async function setClaim(item: number, claim: boolean) {
		if (!send || busy.includes(item)) return;
		busy = [...busy, item];
		try {
			await send(CLAIM_TYPE, { item, claimed: claim });
		} catch {
			// Shown on the event page.
		} finally {
			busy = busy.filter((i) => i !== item);
		}
	}
</script>

{#if !list}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else}
	<section class="overflow-hidden rounded-md border border-default bg-surface">
		<div class="bg-accent-primary px-4 py-3 text-center text-on-accent">
			<Title title={list.title || 'What should we bring?'} />
		</div>
		<ul class="flex flex-col divide-y divide-default px-4">
			{#each list.items as item, i (i)}
				{@const claim = claimed.get(i)}
				<li class="flex items-center justify-between gap-3 py-2">
					<span class="min-w-0 break-words">{item}</span>
					<span class="flex shrink-0 items-center gap-2 text-body-sm">
						{#if claim}
							<span class={'text-secondary' + (claim.sending ? ' opacity-60' : '')}>
								{claim.own ? 'You bring it' : claim.name}
							</span>
							{#if claim.own && send}
								<Button
									variant="mutedLink"
									name="Take back"
									onClick={() => setClaim(i, false)}
									disabled={busy.includes(i)}
								/>
							{/if}
						{:else if send}
							<Button
								variant="link"
								name="I'll bring it"
								onClick={() => setClaim(i, true)}
								disabled={busy.includes(i)}
							/>
						{:else}
							<span class="text-secondary italic">Nobody yet</span>
						{/if}
					</span>
				</li>
			{/each}
		</ul>
		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{claimed.size} of {list.items.length} taken
		</p>
	</section>
{/if}
