<script lang="ts">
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
					encrypted: false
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

	const inputClass =
		'w-full rounded-xl border border-default bg-subtle px-3 py-2 text-lg focus:outline-2 focus:outline-accent-primary disabled:opacity-60';
</script>

<div class="justify-items-center">
	<form onsubmit={create} class="flex w-100 max-w-full flex-col gap-5 px-4" novalidate>
		<Title title="Create an event" size="ExtraLarge" />

		<label class="flex flex-col gap-2">
			<span class="text-lg">What's happening?</span>
			<input
				bind:value={title}
				oninput={() => (error = '')}
				disabled={creating}
				maxlength="120"
				placeholder="Movie night"
				class={inputClass}
			/>
		</label>

		<label class="flex flex-col gap-2">
			<span class="text-lg">Your name</span>
			<input
				bind:value={displayName}
				oninput={() => {
					nameTouched = true;
					error = '';
				}}
				disabled={creating}
				maxlength="80"
				autocomplete="nickname"
				placeholder="Alfred"
				class={inputClass}
			/>
			{#if session.matrix}
				<span class="text-sm text-secondary">Changing it changes your name in all your events</span>
			{/if}
		</label>

		<div class="flex flex-wrap gap-4">
			<label class="flex min-w-40 flex-1 flex-col gap-2">
				<span class="text-lg">Date</span>
				<input
					type="date"
					bind:value={date}
					oninput={() => (error = '')}
					disabled={creating}
					class={inputClass}
				/>
			</label>
			<label class="flex min-w-32 flex-1 flex-col gap-2">
				<span class="text-lg">Time</span>
				<input
					type="time"
					bind:value={time}
					oninput={() => (error = '')}
					disabled={creating}
					class={inputClass}
				/>
			</label>
		</div>
		<span class="-mt-3 text-sm text-secondary">Leave both empty if it isn't decided yet.</span>

		<label class="flex flex-col gap-2">
			<span class="text-lg">Where?</span>
			<input
				bind:value={location}
				disabled={creating}
				maxlength="200"
				autocomplete="street-address"
				placeholder="A.C. Meyers Vænge 15"
				class={inputClass}
			/>
		</label>

		<div class="flex flex-col gap-2">
			<label for="event-picture" class="text-lg">Picture</label>
			<input
				id="event-picture"
				type="file"
				accept="image/*"
				disabled={creating}
				onchange={(e) => {
					image = e.currentTarget.files?.[0] ?? null;
					error = '';
				}}
				class="text-sm text-secondary file:mr-3 file:rounded-xl file:border-0 file:bg-accent-primary file:px-4 file:py-2 file:text-on-accent"
			/>
			{#if preview}
				<img src={preview} alt="" class="h-40 w-full rounded-xl object-cover" />
				<button
					type="button"
					onclick={() => {
						image = null;
						const input = document.getElementById('event-picture') as HTMLInputElement | null;
						if (input) input.value = '';
					}}
					disabled={creating}
					class="w-fit text-sm text-secondary underline"
				>
					Remove picture
				</button>
			{/if}
		</div>

		<label class="flex flex-col gap-2">
			<span class="text-lg">Description</span>
			<textarea
				bind:value={description}
				disabled={creating}
				maxlength="2000"
				rows="4"
				placeholder="What should people know or bring?"
				class={inputClass + ' resize-y'}></textarea>
		</label>

		{#if error}
			<p role="alert" class="rounded-lg bg-cant-go/10 px-3 py-2 text-cant-go">{error}</p>
		{/if}

		<div class="flex flex-col items-center">
			<button
				type="submit"
				disabled={creating}
				class="rounded-xl bg-accent-primary px-4 py-2 text-on-accent transition-opacity disabled:cursor-not-allowed disabled:opacity-60"
			>
				{creating ? 'Creating…' : 'Create event'}
			</button>
		</div>
	</form>
</div>
