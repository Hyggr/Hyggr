<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Plus from '@iconify-svelte/akar-icons/plus';
	import { tick } from 'svelte';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import Title from '../../components/title.svelte';
	import { getClient } from '../../lib/matrix.svelte.ts';
	import type { MessageProps } from '../types.ts';
	import {
		ADD_TYPE,
		bringListState,
		canAdd,
		CLAIM_TYPE,
		canRemove,
		refContent,
		REMOVE_TYPE,
		MAX_ITEM_LENGTH,
		MAX_ITEMS,
		toBringList,
		type Claim,
		type ItemRef
	} from './bringlist.ts';

	/**
	 * A bring-list in the chat: its items, who brings each, buttons to claim a
	 * free item or take back your own, "Add item" for anyone to add more, and
	 * a remove button on items you posted or added (unless someone else brings it).
	 * Until the list is on the server (no `send`), it only shows who brings what.
	 */
	let { message, send }: MessageProps = $props();

	const list = $derived(toBringList(message.custom?.content));
	const bring = $derived(
		list && bringListState(list, message.custom?.related ?? [], message.senderId)
	);
	const me = getClient().getUserId() ?? '';
	const claimed = $derived(bring?.claims ?? new Map<ItemRef, Claim>());

	// Items with a claim or removal on its way, so a second tap doesn't send it twice.
	let busy = $state<ItemRef[]>([]);

	// What you can do about an item: claim it while it's free, or take back your own.
	const CLAIM = { name: "I'll bring it", variant: 'link', claim: true } as const;
	const TAKE_BACK = { name: 'Take back', variant: 'mutedLink', claim: false } as const;

	/** Each item with who brings it (null: free, with a button instead) and what you can do. */
	const rows = $derived(
		(bring?.items ?? []).map((it, _, items) => {
			const { text: item, ref, sending } = it;
			const claim = claimed.get(ref);
			const removable = !!send && canRemove(items, it, claim, me, message.senderId);
			const base = { item, ref, sending, removable };
			// An item you just added can't be claimed until it's on the server.
			if (sending) return { ...base, who: null, whoClass: '', action: null };
			if (!claim) {
				// Until you can claim, just say it's free.
				return send
					? { ...base, who: null, whoClass: '', action: CLAIM }
					: { ...base, who: 'Nobody yet', whoClass: ' italic', action: null };
			}
			return {
				...base,
				who: claim.own ? 'You bring it' : claim.name,
				// Faded until your claim is on the server.
				whoClass: claim.sending ? ' opacity-60' : '',
				action: claim.own && send ? TAKE_BACK : null
			};
		})
	);

	// Adding an item: the field shows after tapping "Add item".
	let adding = $state(false);
	let newItem = $state('');
	let addError = $state('');
	let sendingAdd = $state(false);
	let addForm = $state<HTMLFormElement>();
	let addBox = $state<HTMLDivElement>();

	// The field goes away when the list fills up, so it starts closed again
	// when there's room, rather than reopening with the old text.
	$effect(() => {
		if (bring && bring.items.length >= MAX_ITEMS) adding = false;
	});

	async function startAdding() {
		adding = true;
		newItem = '';
		addError = '';
		await tick();
		addForm?.querySelector('input')?.focus();
	}

	/** Closes the field and puts focus back on "Add item". */
	async function stopAdding() {
		adding = false;
		await tick();
		addBox?.querySelector('button')?.focus();
	}

	async function addItem(e: SubmitEvent) {
		e.preventDefault();
		const item = newItem.trim();
		if (!send || !bring || !item || sendingAdd) return;
		if (
			!canAdd(
				bring.items.map((i) => i.text),
				item
			)
		) {
			addError = 'That’s already on the list.';
			return;
		}
		sendingAdd = true;
		try {
			await send(ADD_TYPE, { item });
			// Ready for the next one, unless you've already started typing it.
			if (newItem.trim() === item) {
				newItem = '';
				addError = '';
			}
		} catch {
			// Shown on the event page.
		} finally {
			sendingAdd = false;
		}
	}

	async function remove(ref: ItemRef) {
		if (!send || busy.includes(ref)) return;
		busy = [...busy, ref];
		try {
			await send(REMOVE_TYPE, refContent(ref));
		} catch {
			// Shown on the event page.
		} finally {
			busy = busy.filter((r) => r !== ref);
		}
	}

	async function setClaim(ref: ItemRef, claim: boolean) {
		if (!send || busy.includes(ref)) return;
		busy = [...busy, ref];
		try {
			await send(CLAIM_TYPE, { ...refContent(ref), claimed: claim });
		} catch {
			// Shown on the event page.
		} finally {
			busy = busy.filter((r) => r !== ref);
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
			{#each rows as row (row.ref)}
				<li class="flex items-center gap-2 py-2">
					<span class={'min-w-0 flex-1 break-words' + (row.sending ? ' opacity-60' : '')}
						>{row.item}</span
					>
					{#if row.who}
						<span class={'shrink-0 text-body-sm text-secondary' + row.whoClass}>{row.who}</span>
					{/if}
					{#if row.action}
						{@const action = row.action}
						<Button
							variant={action.variant}
							name={action.name}
							onClick={() => setClaim(row.ref, action.claim)}
							disabled={busy.includes(row.ref)}
							class="shrink-0"
						/>
					{/if}
					{#if row.removable}
						<Button
							variant="icon"
							ariaLabel="Remove {row.item}"
							onClick={() => remove(row.ref)}
							disabled={busy.includes(row.ref)}
						>
							<Cross class="h-4 w-4 text-secondary" aria-hidden="true" />
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
		{#if send && bring && bring.items.length < MAX_ITEMS}
			<div bind:this={addBox} class="flex flex-col border-t border-default px-4 py-2">
				{#if adding}
					<form bind:this={addForm} onsubmit={addItem} class="flex flex-col gap-2">
						<div class="flex items-center gap-2">
							<InputField
								label="New item"
								hideLabel
								bind:value={newItem}
								oninput={() => (addError = '')}
								onkeydown={(e) => e.key === 'Escape' && stopAdding()}
								placeholder="e.g. Napkins"
								maxlength={MAX_ITEM_LENGTH}
								class="min-w-0 flex-1"
							/>
							<Button type="submit" name="Add" disabled={!newItem.trim() || sendingAdd} />
						</div>
						<ErrorMessage message={addError} />
						<Button variant="mutedLink" name="Done" onClick={stopAdding} class="self-start" />
					</form>
				{:else}
					<Button variant="link" onClick={startAdding} class="self-start py-1">
						<Plus class="h-4 w-4" aria-hidden="true" />
						Add item
					</Button>
				{/if}
			</div>
		{/if}
		<p class="border-t border-default px-4 py-2 text-body-sm text-secondary">
			{claimed.size} of {bring?.items.length} taken
		</p>
	</section>
{/if}
