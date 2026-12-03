<script lang="ts">
	import { errorMessage } from '../../lib/errors.ts';
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import type { CreateProps } from '../types.ts';
	import { MAX_ITEM_LENGTH, MAX_ITEMS, postBringList } from './bringlist.ts';

	/** The sheet for posting a bring-list: an optional title and 1 to 20 items. */
	let { roomId, onSend }: CreateProps = $props();

	// A modal <dialog> styled as a sheet from the bottom, like the wheel's.
	let sheet = $state<HTMLDialogElement>();
	let title = $state('');
	let items = $state(['', '']);
	let error = $state('');
	let sending = $state(false);

	const filled = $derived(items.map((i) => i.trim()).filter(Boolean));

	/** Opens the sheet with two empty items. */
	export function open() {
		title = '';
		items = ['', ''];
		error = '';
		sheet?.showModal();
	}

	function close() {
		sheet?.close();
	}

	// Tapping the dimmed backdrop: the click lands on the <dialog> itself.
	function onSheetClick(e: MouseEvent) {
		if (e.target === sheet) close();
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!filled.length || sending) return;
		sending = true;
		error = '';
		try {
			onSend();
			await postBringList(roomId, title.trim(), filled);
			close();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			sending = false;
		}
	}
</script>

<dialog
	bind:this={sheet}
	onclick={onSheetClick}
	aria-labelledby="create-bringlist-title"
	class="mx-auto mt-auto above-keyboard w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col starting:open:translate-y-full"
>
	<header class="flex items-center gap-3 border-b border-default px-4 py-3">
		<h2 id="create-bringlist-title" class="flex-1 text-h3">Bring list</h2>
		<Button variant="icon" ariaLabel="Close" onClick={close}>
			<Cross class="h-5 w-5" aria-hidden="true" />
		</Button>
	</header>
	<form
		onsubmit={submit}
		class="flex flex-col gap-4 overflow-y-auto px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]"
	>
		<InputField
			label="Title (optional)"
			bold
			id="bringlist-title"
			bind:value={title}
			placeholder="What should we bring?"
			maxlength={140}
		/>
		<fieldset class="flex flex-col gap-2">
			<legend class="mb-2 text-label">Items</legend>
			{#each items as _, i (i)}
				<div class="flex items-center gap-2">
					<InputField
						label="Item {i + 1}"
						hideLabel
						bind:value={items[i]}
						id="bringlist-item-{i}"
						placeholder={i === 0 ? 'Drinks' : i === 1 ? 'Chips' : 'Item ' + (i + 1)}
						maxlength={MAX_ITEM_LENGTH}
						class="min-w-0 flex-1"
					/>
					{#if items.length > 1}
						<Button
							variant="icon"
							ariaLabel="Remove item {i + 1}"
							onClick={() => (items = items.filter((_, j) => j !== i))}
						>
							<Cross class="h-4 w-4" aria-hidden="true" />
						</Button>
					{/if}
				</div>
			{/each}
			{#if items.length < MAX_ITEMS}
				<Button
					variant="link"
					name="Add an item"
					onClick={() => (items = [...items, ''])}
					class="self-start"
				/>
			{/if}
		</fieldset>
		<ErrorMessage message={error} />
		<div class="flex justify-end gap-2">
			<Button variant="secondary" name="Cancel" onClick={close} />
			<Button type="submit" name="Post list" disabled={!filled.length || sending} />
		</div>
	</form>
</dialog>
