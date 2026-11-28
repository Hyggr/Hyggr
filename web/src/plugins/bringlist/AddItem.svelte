<script lang="ts">
	import Plus from '@iconify-svelte/akar-icons/plus';
	import { tick } from 'svelte';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import type { MessageProps } from '../types.ts';
	import { ADD_TYPE, canAdd, MAX_ITEM_LENGTH, type Item } from './bringlist.ts';

	/**
	 * "Add item" under a bring-list: tapping it opens a field to add items, one
	 * after another, until Done. Shown only while the list has room, so it
	 * starts closed again once a full list gets room.
	 */
	let {
		items,
		send
	}: {
		/** The list's items, to tell a duplicate. */
		items: Item[];
		send: NonNullable<MessageProps['send']>;
	} = $props();

	let adding = $state(false);
	let text = $state('');
	let error = $state('');
	let sending = $state(false);
	let box = $state<HTMLDivElement>();

	function start() {
		adding = true;
		text = '';
		error = '';
	}

	/** Closes the field and puts focus back on "Add item". */
	async function stop() {
		adding = false;
		await tick();
		box?.querySelector('button')?.focus();
	}

	async function add(e: SubmitEvent) {
		e.preventDefault();
		const item = text.trim();
		if (!item || sending) return;
		if (!canAdd(items, item)) {
			error = 'That’s already on the list.';
			return;
		}
		sending = true;
		try {
			await send(ADD_TYPE, { item });
			// Ready for the next one, unless you've already started typing it.
			if (text.trim() === item) {
				text = '';
				error = '';
			}
		} catch {
			// Shown on the event page.
		} finally {
			sending = false;
		}
	}
</script>

<div bind:this={box} class="flex flex-col border-t border-default px-4 py-2">
	{#if adding}
		<form onsubmit={add} class="flex flex-col gap-2">
			<div class="flex items-center gap-2">
				<InputField
					label="New item"
					hideLabel
					autofocus
					bind:value={text}
					oninput={() => (error = '')}
					onkeydown={(e) => e.key === 'Escape' && stop()}
					placeholder="e.g. Napkins"
					maxlength={MAX_ITEM_LENGTH}
					class="min-w-0 flex-1"
				/>
				<Button type="submit" name="Add" disabled={!text.trim() || sending} />
			</div>
			<ErrorMessage message={error} />
			<Button variant="mutedLink" name="Done" onClick={stop} class="self-start" />
		</form>
	{:else}
		<Button variant="link" onClick={start} class="self-start py-1">
			<Plus class="h-4 w-4" aria-hidden="true" />
			Add item
		</Button>
	{/if}
</div>
