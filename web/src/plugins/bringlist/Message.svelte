<script lang="ts">
	import Button from '../../components/button.svelte';
	import Title from '../../components/title.svelte';
	import type { MessageProps } from '../types.ts';
	import { claims, CLAIM_TYPE, toBringList, type Claim } from './bringlist.ts';

	/**
	 * A bring-list in the chat: its items, who brings each, and buttons to
	 * claim a free item or take back your own. Until the list is on the server
	 * (no `send`), it only shows who brings what.
	 */
	let { message, send }: MessageProps = $props();

	const list = $derived(toBringList(message.custom?.content));
	const claimed = $derived(
		list ? claims(list, message.custom?.related ?? []) : new Map<number, Claim>()
	);

	// Items with a claim on its way, so a second tap doesn't send it twice.
	let busy = $state<number[]>([]);

	// What you can do about an item: claim it while it's free, or take back your own.
	const CLAIM = { name: "I'll bring it", variant: 'link', claim: true } as const;
	const TAKE_BACK = { name: 'Take back', variant: 'mutedLink', claim: false } as const;

	/** Each item with who brings it (null: free, with a button instead) and what you can do. */
	const rows = $derived(
		(list?.items ?? []).map((item, i) => {
			const claim = claimed.get(i);
			if (!claim) {
				// Until you can claim, just say it's free.
				return send
					? { item, who: null, whoClass: '', action: CLAIM }
					: { item, who: 'Nobody yet', whoClass: ' italic', action: null };
			}
			return {
				item,
				who: claim.own ? 'You bring it' : claim.name,
				// Faded until your claim is on the server.
				whoClass: claim.sending ? ' opacity-60' : '',
				action: claim.own && send ? TAKE_BACK : null
			};
		})
	);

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
			{#each rows as row, i (i)}
				<li class="flex items-center gap-2 py-2">
					<span class="min-w-0 flex-1 break-words">{row.item}</span>
					{#if row.who}
						<span class={'shrink-0 text-body-sm text-secondary' + row.whoClass}>{row.who}</span>
					{/if}
					{#if row.action}
						{@const action = row.action}
						<Button
							variant={action.variant}
							name={action.name}
							onClick={() => setClaim(i, action.claim)}
							disabled={busy.includes(i)}
							class="shrink-0"
						/>
					{/if}
				</li>
			{/each}
		</ul>
		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{claimed.size} of {list.items.length} taken
		</p>
	</section>
{/if}
