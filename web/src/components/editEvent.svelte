<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import type { DetailsChanges } from '../lib/eventRoom.svelte.ts';
	import { toDateField, toTimeField } from '../lib/format.ts';
	import type { EventDetails } from '../lib/matrix.svelte.ts';
	import Button from './button.svelte';
	import ErrorMessage from './errorMessage.svelte';
	import InputField from './inputField.svelte';

	let {
		details,
		onSave,
		onClose,
		onDelete,
		picture
	}: {
		/** Shown first in the form, above the title field, e.g. the event's picture with a button to change it. */
		picture?: Snippet;
		/** What the form starts from. Later changes don't overwrite what's being typed. */
		details: Pick<EventDetails, 'title' | 'description' | 'date' | 'location'>;
		/** Saves the changed fields. If it throws, the pop-up stays open with the error. */
		onSave: (changes: DetailsChanges) => Promise<void>;
		/** Called when the pop-up has closed, saved or not. */
		onClose: () => void;
		/**
		 * Deletes the event, after asking "Are you sure?". Without it there's no
		 * delete button. If it throws, the pop-up stays open with the error.
		 */
		onDelete?: () => Promise<void>;
	} = $props();

	const uid = $props.id();

	// The date and time fields' values, in your timezone.
	function toFields(date: string | null) {
		const d = date ? new Date(date) : null;
		if (!d || Number.isNaN(d.getTime())) return { date: '', time: '' };
		return { date: toDateField(d), time: toTimeField(d) };
	}

	const initial = untrack(() => ({
		title: details.title ?? '',
		description: details.description ?? '',
		location: details.location ?? '',
		...toFields(details.date)
	}));
	let form = $state({ ...initial });
	let error = $state('');
	let saving = $state(false);
	let confirmingDelete = $state(false);
	let deleting = $state(false);
	const busy = $derived(saving || deleting);

	// A modal <dialog>: the browser traps focus in it and closes it on Escape.
	// Tapping outside doesn't close it, so edits aren't lost by accident.
	let dialog = $state<HTMLDialogElement>();
	$effect(() => dialog?.showModal());

	async function remove() {
		if (!onDelete || busy) return;
		error = '';
		deleting = true;
		try {
			await onDelete();
			dialog?.close();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			deleting = false;
		}
	}

	async function save(e: SubmitEvent) {
		e.preventDefault();
		if (busy || confirmingDelete) return;
		const title = form.title.trim();
		const description = form.description.trim();
		const location = form.location.trim();
		if (!title) {
			error = 'Enter a title.';
			return;
		}
		// Only what was changed is saved, so the rest keeps its exact value.
		const changes: DetailsChanges = {};
		if (title !== initial.title) changes.title = title;
		if (description !== initial.description) changes.description = description;
		if (location !== initial.location) changes.location = location || null;
		if (form.date !== initial.date || form.time !== initial.time) {
			if (form.time && !form.date) {
				error = 'Pick a date for the time.';
				return;
			}
			if (form.date && !form.time) {
				error = 'Pick a time too.';
				return;
			}
			const when = form.date ? new Date(`${form.date}T${form.time}`) : null;
			if (when && Number.isNaN(when.getTime())) {
				error = "That date or time doesn't look right.";
				return;
			}
			changes.date = when?.toISOString() ?? null;
		}
		error = '';
		saving = true;
		try {
			if (Object.keys(changes).length) await onSave(changes);
			dialog?.close();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			saving = false;
		}
	}
</script>

<dialog
	bind:this={dialog}
	onclose={onClose}
	oncancel={(e) => busy && e.preventDefault()}
	aria-labelledby="{uid}-title"
	class="mx-auto mt-auto mb-0 max-h-[90dvh] w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col sm:mb-auto sm:rounded-b-md sm:border-b starting:open:translate-y-full"
>
	<form onsubmit={save} class="flex min-h-0 flex-col" novalidate>
		<h2 id="{uid}-title" class="border-b border-default px-4 py-3 text-h2">Edit event</h2>
		<div class="flex flex-col gap-5 overflow-y-auto p-4">
			{@render picture?.()}
			<InputField
				label="What's happening?"
				bind:value={form.title}
				oninput={() => (error = '')}
				disabled={busy || confirmingDelete}
				maxlength={120}
				placeholder="Movie night"
			/>
			<div class="flex flex-wrap gap-4">
				<InputField
					label="Date"
					type="date"
					bind:value={form.date}
					oninput={() => (error = '')}
					disabled={busy || confirmingDelete}
					class="min-w-40 flex-1"
				/>
				<InputField
					label="Time"
					type="time"
					bind:value={form.time}
					oninput={() => (error = '')}
					disabled={busy || confirmingDelete}
					class="min-w-32 flex-1"
				/>
			</div>
			<span class="-mt-3 text-body-sm text-secondary"
				>Leave both empty if it isn't decided yet.</span
			>
			<InputField
				label="Where?"
				bind:value={form.location}
				disabled={busy || confirmingDelete}
				maxlength={200}
				autocomplete="street-address"
				placeholder="A.C. Meyers Vænge 15"
			/>
			<InputField
				label="Description"
				multiline
				bind:value={form.description}
				disabled={busy || confirmingDelete}
				maxlength={2000}
				placeholder="What should people know or bring?"
			/>
			{#if onDelete}
				<Button
					name="Delete event"
					variant="danger"
					onClick={() => {
						error = '';
						confirmingDelete = true;
					}}
					disabled={busy || confirmingDelete}
				/>
			{/if}
		</div>
		<div
			class="flex flex-col gap-3 border-t border-default px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
		>
			{#if confirmingDelete}
				<p role="alert" class="text-body">
					<span class="font-bold">Are you sure?</span> The event, its chat and its answers are deleted
					for everyone. This can't be undone.
				</p>
			{/if}
			<ErrorMessage message={error} />
			{#if confirmingDelete}
				<div class="flex gap-3">
					<Button
						name="Keep event"
						variant="secondary"
						onClick={() => (confirmingDelete = false)}
						disabled={busy}
						class="flex-1"
					/>
					<Button
						name={deleting ? 'Deleting…' : 'Yes, delete'}
						variant="danger"
						onClick={remove}
						disabled={busy}
						class="flex-1"
					/>
				</div>
			{:else}
				<div class="flex gap-3">
					<Button
						name="Cancel"
						variant="secondary"
						onClick={() => dialog?.close()}
						disabled={busy}
						class="flex-1"
					/>
					<Button
						type="submit"
						name={saving ? 'Saving…' : 'Save changes'}
						disabled={busy}
						class="flex-1"
					/>
				</div>
			{/if}
		</div>
	</form>
</dialog>
