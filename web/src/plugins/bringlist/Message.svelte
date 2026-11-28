<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Button from '../../components/button.svelte';
	import Title from '../../components/title.svelte';
	import type { MessageProps } from '../types.ts';
	import AddItem from './AddItem.svelte';
	import {
		bringListState,
		claimContent,
		CLAIM_TYPE,
		removeContent,
		REMOVE_TYPE,
		toBringList,
		type ItemRef
	} from './bringlist.ts';

	/**
	 * A bring-list in the chat: its items, who brings each, buttons to claim a
	 * free item or take back your own, "Add item" for anyone to add more, and
	 * a remove button on items you may remove. Until the list is on the server
	 * (no `send`), it only shows who brings what.
	 */
	let { message, send }: MessageProps = $props();

	const bring = $derived.by(() => {
		const list = toBringList(message.custom?.content);
		return (
			list &&
			bringListState(list, message.custom?.related ?? [], {
				userId: message.senderId,
				own: message.own
			})
		);
	});

	// Items with a claim or removal on its way, so a second tap doesn't send it twice.
	let busy = $state<ItemRef[]>([]);

	/** Sends a follow-up about an item: a claim, taking it back, or removing it. */
	async function act(ref: ItemRef, type: string, content: Record<string, unknown>) {
		if (!send || busy.includes(ref)) return;
		busy = [...busy, ref];
		try {
			await send(type, content);
		} catch {
			// Shown on the event page.
		} finally {
			busy = busy.filter((r) => r !== ref);
		}
	}
</script>

{#if !bring}
	<p class="rounded-md border border-default bg-canvas px-4 py-2">{message.body}</p>
{:else}
	<section class="overflow-hidden rounded-md border border-default bg-surface">
		<div class="bg-accent-primary px-4 py-3 text-center text-on-accent">
			<Title title={bring.title || 'What should we bring?'} />
		</div>
		<ul class="flex flex-col divide-y divide-default px-4">
			{#each bring.items as item (item.ref)}
				{@const claim = item.claim}
				<li class="flex items-center gap-2 py-2">
					<span class={'min-w-0 flex-1 break-words' + (item.sending ? ' opacity-60' : '')}
						>{item.text}</span
					>
					{#if claim}
						<!-- Faded until your claim is on the server. -->
						<span
							class={'shrink-0 text-body-sm text-secondary' + (claim.sending ? ' opacity-60' : '')}
							>{claim.own ? 'You bring it' : claim.name}</span
						>
						{#if claim.own && send}
							<Button
								variant="mutedLink"
								name="Take back"
								onClick={() => act(item.ref, CLAIM_TYPE, claimContent(item.ref, false))}
								disabled={busy.includes(item.ref)}
								class="shrink-0"
							/>
						{/if}
					{:else if !send}
						<!-- Until you can claim, just say it's free. -->
						<span class="shrink-0 text-body-sm text-secondary italic">Nobody yet</span>
					{:else if item.canClaim}
						<Button
							variant="link"
							name="I'll bring it"
							onClick={() => act(item.ref, CLAIM_TYPE, claimContent(item.ref, true))}
							disabled={busy.includes(item.ref)}
							class="shrink-0"
						/>
					{/if}
					{#if send && item.canRemove}
						<Button
							variant="icon"
							ariaLabel="Remove {item.text}"
							onClick={() => act(item.ref, REMOVE_TYPE, removeContent(item.ref))}
							disabled={busy.includes(item.ref)}
						>
							<Cross class="h-4 w-4 text-secondary" aria-hidden="true" />
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
		{#if send && !bring.full}
			<AddItem items={bring.items} {send} />
		{/if}
		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{bring.taken} of {bring.items.length} taken
		</p>
	</section>
{/if}
