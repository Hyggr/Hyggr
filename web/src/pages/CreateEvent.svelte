<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import Button from '../components/button.svelte';
	import Checkbox from '../components/checkbox.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import IconPicker from '../components/iconPicker.svelte';
	import { DEFAULT_ICON } from '../lib/eventIcons.ts';
	import IntegerField from '../components/integerField.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import { api } from '../lib/api.ts';
	import {
		LIMIT_ERROR,
		parseLimit,
		pictureError,
		setPicture,
		updateDetails
	} from '../lib/eventRoom.svelte.ts';
	import { eventPath } from '../lib/format.ts';
	import { joinEvent } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	// TODO: the real design. This is the smallest form that makes an event.
	let title = $state('');
	let description = $state('');
	let date = $state('');
	let time = $state('');
	let location = $state('');
	let image = $state<File | null>(null);
	let icon = $state<string>(DEFAULT_ICON);
	let limit = $state('');
	// The chosen picture, shown before it's uploaded. It replaces the icon.
	let preview = $derived(image ? URL.createObjectURL(image) : null);
	$effect(() => {
		const url = preview;
		return () => {
			if (url) URL.revokeObjectURL(url);
		};
	});
	let error = $state('');
	let creating = $state(false);
	let encrypted = $state(false);

	// The event is created for your account: only accounts with a password get
	// here (App.svelte sends guests home). You are invited to the event's room,
	// and join it.
	async function create(e: SubmitEvent) {
		e.preventDefault();
		if (creating) return;
		const signedIn = session.matrix;
		if (!signedIn) return;
		if (!title.trim()) {
			error = 'Enter a title.';
			return;
		}
		const maxParticipants = parseLimit(limit);
		if (maxParticipants === undefined) {
			error = LIMIT_ERROR;
			return;
		}
		if (time && !date) {
			error = 'Pick a date for the time.';
			return;
		}
		if (date && !time) {
			error = 'Pick a time too.';
			return;
		}
		// The date and time are in your timezone; stored as an exact moment.
		const when = date ? new Date(`${date}T${time}`) : null;
		if (when && Number.isNaN(when.getTime())) {
			error = "That date or time doesn't look right.";
			return;
		}
		error = '';
		creating = true;
		try {
			const created = await api.createEvent(
				{
					title: title.trim(),
					description: description.trim() || undefined,
					date: when?.toISOString() ?? null,
					location: location.trim() || null,
					encrypted
				},
				signedIn.accessToken
			);
			await joinEvent(created.roomId);

			// The server takes the title, description, date and place; the icon,
			// participant limit and picture go into the room as its organiser. The
			// event exists by now, so open it even if this fails.
			try {
				await updateDetails(created.roomId, {
					icon,
					...(maxParticipants ? { maxParticipants } : {})
				});
				if (image) await setPicture(created.roomId, image);
			} catch (e) {
				console.error("Couldn't save all of the event's details:", e);
			}
			navigate(eventPath(created.roomId));
		} catch (e) {
			error = errorMessage(e);
		} finally {
			creating = false;
		}
	}
</script>

<div class="flex flex-col items-center">
	<form onsubmit={create} class="flex w-100 max-w-full flex-col gap-5 px-4 pb-10" novalidate>
		<Title title="Create an event" size="ExtraLarge" />

		<InputField
			label="What's happening?"
			bind:value={title}
			oninput={() => (error = '')}
			disabled={creating}
			maxlength={120}
			placeholder="Movie night"
		/>

		<div class="flex flex-wrap gap-4">
			<InputField
				label="Date"
				type="date"
				bind:value={date}
				oninput={() => (error = '')}
				disabled={creating}
				class="min-w-40 flex-1"
			/>
			<InputField
				label="Time"
				type="time"
				bind:value={time}
				oninput={() => (error = '')}
				disabled={creating}
				class="min-w-32 flex-1"
			/>
		</div>
		<span class="-mt-3 text-body-sm text-secondary">Leave both empty if it isn't decided yet.</span>

		<InputField
			label="Where?"
			bind:value={location}
			disabled={creating}
			maxlength={200}
			autocomplete="street-address"
			placeholder="A.C. Meyers Vænge 15"
		/>

		<IconPicker
			bind:value={icon}
			picture={preview}
			onPicture={(file) => {
				error = pictureError(file);
				if (!error) image = file;
			}}
			onRemovePicture={() => (image = null)}
			disabled={creating}
		/>
		<IntegerField
			label="Participant limit"
			bind:value={limit}
			disabled={creating}
			placeholder="No limit"
			hint="Those who can't go don't count"
		/>
		<Checkbox
			label="Encrypt event"
			hint="If enabled, only people in the event can read the chat. This can't be turned off later."
			bind:checked={encrypted}
			disabled={creating}
		/>
		<InputField
			label="Description"
			multiline
			bind:value={description}
			disabled={creating}
			maxlength={2000}
			placeholder="What should people know or bring?"
		/>

		<ErrorMessage message={error} />

		<div class="flex flex-row justify-center gap-3">
			<Button
				name="Cancel"
				variant="secondary"
				onClick={() => navigate('/home')}
				disabled={creating}
				class="w-36 justify-center"
			/>
			<Button
				type="submit"
				name={creating ? 'Creating…' : 'Create event'}
				disabled={creating}
				class="w-36 justify-center"
			/>
		</div>
	</form>
</div>
