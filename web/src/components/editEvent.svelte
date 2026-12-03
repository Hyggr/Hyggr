<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import { untrack } from 'svelte';
	import {
		LIMIT_ERROR,
		parseLimit,
		pictureError,
		pictureUrl,
		type DetailsChanges
	} from '../lib/eventRoom.svelte.ts';
	import { toDateField, toTimeField } from '../lib/format.ts';
	import type { EventDetails } from '../lib/matrix.svelte.ts';
	import Button from './button.svelte';
	import ErrorMessage from './errorMessage.svelte';
	import { DEFAULT_ICON } from '../lib/eventIcons.ts';
	import IconPicker from './iconPicker.svelte';
	import IntegerField from './integerField.svelte';
	import InputField from './inputField.svelte';

	let {
		details,
		onSave,
		onClose,
		onDelete,
		picture = null,
		canChangePicture = false
	}: {
		/** The event's picture as an mxc:// URL, or null when its icon shows. */
		picture?: string | null;
		/** Whether you may change the picture. Otherwise you only pick the icon. */
		canChangePicture?: boolean;
		/** What the form starts from. Later changes don't overwrite what's being typed. */
		details: Pick<
			EventDetails,
			'title' | 'description' | 'date' | 'location' | 'icon' | 'maxParticipants'
		>;
		/**
		 * Saves the changed fields, and the new picture: a file to upload, null
		 * to remove it, or undefined to keep it. If it throws, the pop-up stays
		 * open with the error.
		 */
		onSave: (changes: DetailsChanges, picture?: File | null) => Promise<void>;
		/** Called when the pop-up has closed, saved or not. */
		onClose: () => void;
		/**
		 * Deletes the event, once the user confirms. Without it there's no delete
		 * button. If it throws, the pop-up stays open with the error.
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
		icon: details.icon || DEFAULT_ICON,
		limit: details.maxParticipants ? String(details.maxParticipants) : '',
		...toFields(details.date)
	}));
	let form = $state({ ...initial });

	// The current picture, loaded with the access token (see pictureUrl).
	let currentPicture = $state<string | null>(null);
	$effect(() => {
		currentPicture = null;
		if (!picture) return;
		let current = true;
		pictureUrl(picture, 800, 400)
			.then((url) => current && (currentPicture = url))
			.catch(() => {});
		return () => (current = false);
	});
	// A file to upload, null to remove the picture, undefined to keep it.
	let newPicture = $state<File | null | undefined>(undefined);
	const preview = $derived(newPicture ? URL.createObjectURL(newPicture) : null);
	$effect(() => {
		const url = preview;
		return () => {
			if (url) URL.revokeObjectURL(url);
		};
	});
	const shownPicture = $derived(newPicture === undefined ? currentPicture : preview);
	let error = $state('');
	// "confirm" asks whether to delete the event; the fields are locked then.
	let mode = $state<'edit' | 'saving' | 'confirm' | 'deleting'>('edit');
	const busy = $derived(mode === 'saving' || mode === 'deleting');
	const confirming = $derived(mode === 'confirm' || mode === 'deleting');

	// A modal <dialog>: the browser traps focus in it and closes it on Escape.
	// Tapping outside doesn't close it, so edits aren't lost by accident.
	let dialog = $state<HTMLDialogElement>();
	$effect(() => dialog?.showModal());

	// Runs action in the busy mode, then closes the pop-up, or shows the error
	// and goes back to the mode it started in.
	async function run(busyMode: 'saving' | 'deleting', action: () => Promise<void>) {
		const from = mode;
		error = '';
		mode = busyMode;
		try {
			await action();
			dialog?.close();
		} catch (e) {
			error = errorMessage(e);
			mode = from;
		}
	}

	async function save(e: SubmitEvent) {
		e.preventDefault();
		if (mode !== 'edit') return;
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
		if (form.icon !== initial.icon) changes.icon = form.icon;
		if (form.limit.trim() !== initial.limit) {
			const limit = parseLimit(form.limit);
			if (limit === undefined) {
				error = LIMIT_ERROR;
				return;
			}
			changes.maxParticipants = limit;
		}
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
		// Picking an icon only removes a picture there was.
		const pictureChange = newPicture === null && !picture ? undefined : newPicture;
		await run('saving', async () => {
			if (Object.keys(changes).length || pictureChange !== undefined)
				await onSave(changes, pictureChange);
		});
	}
</script>

<dialog
	bind:this={dialog}
	onclose={onClose}
	oncancel={(e) => busy && e.preventDefault()}
	aria-labelledby="{uid}-title"
	class="mx-auto mt-auto above-keyboard w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col sm:mb-auto sm:rounded-b-md sm:border-b starting:open:translate-y-full"
>
	<form onsubmit={save} class="flex min-h-0 flex-col" novalidate>
		<h2 id="{uid}-title" class="border-b border-default px-4 py-3 text-h2">Edit event</h2>
		<div class="flex flex-col gap-5 overflow-y-auto p-4">
			<InputField
				label="What's happening?"
				bind:value={form.title}
				oninput={() => (error = '')}
				disabled={mode !== 'edit'}
				maxlength={120}
				placeholder="Movie night"
			/>
			<div class="flex flex-wrap gap-4">
				<InputField
					label="Date"
					type="date"
					bind:value={form.date}
					oninput={() => (error = '')}
					disabled={mode !== 'edit'}
					class="min-w-40 flex-1"
				/>
				<InputField
					label="Time"
					type="time"
					bind:value={form.time}
					oninput={() => (error = '')}
					disabled={mode !== 'edit'}
					class="min-w-32 flex-1"
				/>
			</div>
			<span class="-mt-3 text-body-sm text-secondary"
				>Leave both empty if it isn't decided yet.</span
			>
			<InputField
				label="Where?"
				bind:value={form.location}
				disabled={mode !== 'edit'}
				maxlength={200}
				autocomplete="street-address"
				placeholder="A.C. Meyers Vænge 15"
			/>
			<InputField
				label="Description"
				multiline
				bind:value={form.description}
				disabled={mode !== 'edit'}
				maxlength={2000}
				placeholder="What should people know or bring?"
			/>
			<IconPicker
				bind:value={form.icon}
				picture={canChangePicture ? shownPicture : null}
				onPicture={canChangePicture
					? (file) => {
							error = pictureError(file);
							if (!error) newPicture = file;
						}
					: undefined}
				onRemovePicture={() => (newPicture = null)}
				disabled={mode !== 'edit'}
			/>
			<IntegerField
				label="Participant limit"
				bind:value={form.limit}
				disabled={mode !== 'edit'}
				placeholder="No limit"
				hint="Those who can't go don't count"
			/>
			{#if onDelete}
				<Button
					name="Delete event"
					variant="dangerLink"
					onClick={() => {
						error = '';
						mode = 'confirm';
					}}
					disabled={mode !== 'edit'}
					class="self-start"
				/>
			{/if}
		</div>
		<div
			class="flex flex-col gap-3 border-t border-default px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
		>
			{#if confirming}
				<p role="alert" class="text-body">
					<span class="font-bold">Are you sure?</span> The event, its chat and its answers are deleted
					for everyone. This can't be undone.
				</p>
			{/if}
			<ErrorMessage message={error} />
			<div class="flex gap-3">
				<Button
					name={confirming ? 'Keep event' : 'Cancel'}
					variant="secondary"
					onClick={confirming ? () => (mode = 'edit') : () => dialog?.close()}
					disabled={busy}
					class="flex-1"
				/>
				{#if confirming && onDelete}
					<Button
						name={mode === 'deleting' ? 'Deleting…' : 'Yes, delete'}
						variant="danger"
						onClick={() => run('deleting', onDelete)}
						disabled={busy}
						class="flex-1"
					/>
				{:else}
					<Button
						type="submit"
						name={mode === 'saving' ? 'Saving…' : 'Save changes'}
						disabled={busy}
						class="flex-1"
					/>
				{/if}
			</div>
		</div>
	</form>
</dialog>
