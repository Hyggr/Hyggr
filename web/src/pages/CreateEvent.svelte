<script lang="ts">
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import Title from '../components/title.svelte';
	import { api } from '../lib/api.ts';
	import { setMyName, setPicture, updateDetails } from '../lib/eventRoom.svelte.ts';
	import { eventPath } from '../lib/format.ts';
	import { joinEvent, matrix, start } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	// TODO: the real design. This is the smallest form that makes an event.
	let title = $state('');
	let displayName = $state('');
	let description = $state('');
	let date = $state('');
	let time = $state('');
	let location = $state('');
	let image = $state<File | null>(null);
	// Shown under the picture field before uploading.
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
	// Signed in, start from your current name (it loads after the first sync),
	// unless you've already typed one.
	let nameTouched = false;
	$effect(() => {
		if (session.matrix && !nameTouched) displayName = matrix.displayName;
	});

	// Signed in, the event is created for your account. Otherwise the server makes
	// a name-only account for you, and the web app signs in with it. Either way you
	// are invited to the event's room, and join it.
	async function create(e: SubmitEvent) {
		e.preventDefault();
		if (creating) return;
		const signedIn = session.matrix;
		const name = displayName.trim();
		if (!title.trim()) {
			error = 'Enter a title.';
			return;
		}
		if (!name) {
			error = 'Enter your name.';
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
		if (image && !image.type.startsWith('image/')) {
			error = 'The picture must be an image file.';
			return;
		}
		if (image && image.size > 10 * 1024 * 1024) {
			error = 'The picture can be at most 10 MB.';
			return;
		}
		error = '';
		creating = true;
		try {
			// Signed in, the server uses your account's name, so change that first.
			if (signedIn && name !== matrix.displayName) await setMyName(name);
			const created = await api.createEvent(
				{
					title: title.trim(),
					description: description.trim() || undefined,
					displayName: signedIn ? undefined : name,
					encrypted: true
				},
				signedIn?.accessToken
			);
			if (created.accessToken && created.deviceId) {
				await start({
					userId: created.userId,
					accessToken: created.accessToken,
					deviceId: created.deviceId,
					hasPassword: false
				});
			}
			await joinEvent(created.roomId);

			// The server takes the title and description; the date, place and picture
			// go into the room as its organiser. The event exists by now, so open it
			// even if this fails.
			try {
				if (when || location.trim()) {
					await updateDetails(created.roomId, {
						date: when?.toISOString() ?? null,
						location: location.trim() || null
					});
				}
				if (image) await setPicture(created.roomId, image);
			} catch (e) {
				console.error("Couldn't save all of the event's details:", e);
			}
			navigate(eventPath(created.roomId));
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			creating = false;
		}
	}
</script>

<div class="justify-items-center">
	<form onsubmit={create} class="flex w-100 max-w-full flex-col gap-5 px-4" novalidate>
		<Title title="Create an event" size="ExtraLarge" />

		<InputField
			label="What's happening?"
			bind:value={title}
			oninput={() => (error = '')}
			disabled={creating}
			maxlength={120}
			placeholder="Movie night"
		/>

		<InputField
			label="Your name"
			bind:value={displayName}
			oninput={() => {
				nameTouched = true;
				error = '';
			}}
			disabled={creating}
			maxlength={80}
			autocomplete="nickname"
			placeholder="Alfred"
			hint={session.matrix ? 'Changing it changes your name in all your events' : undefined}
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

		<div class="flex flex-col gap-2">
			<label for="event-picture" class="text-label">Picture</label>
			<input
				id="event-picture"
				type="file"
				accept="image/*"
				disabled={creating}
				onchange={(e) => {
					image = e.currentTarget.files?.[0] ?? null;
					error = '';
				}}
				class="text-body-sm text-secondary file:mr-3 file:rounded-md file:border-0 file:bg-accent-primary file:px-4 file:py-2 file:text-label-sm file:text-on-accent"
			/>
			{#if preview}
				<img src={preview} alt="" class="h-40 w-full rounded-md object-cover" />
				<button
					type="button"
					onclick={() => {
						image = null;
						const input = document.getElementById('event-picture') as HTMLInputElement | null;
						if (input) input.value = '';
					}}
					disabled={creating}
					class="w-fit text-body-sm text-secondary underline"
				>
					Remove picture
				</button>
			{/if}
		</div>
		<label class="flex items-start gap3">
				<input 
					type="checkbox"
					bind:checked={encrypted}
					disabled={creating}
					class="mt-1 size-5 accent-accent-primary"
				/>
				<span class="flex flex-col gap-1">
					<span class="text-label">Encrypt event</span>
					<span class="text-body-sm text-secondary">
						if enabled, only people in the event can read the chat. This can't be turned off later.
					</span>
				</span>
		</label>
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
