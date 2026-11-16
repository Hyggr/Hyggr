<script lang="ts">
	import Button from '../components/button.svelte';
	import SearchField from '../components/searchField.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import { api } from '../lib/api.ts';
	import { joinEvent, start } from '../lib/matrix.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	// TODO: the real design. This is the smallest form that makes an event.
	let title = $state('');
	let displayName = $state('');
	let error = $state('');
	let creating = $state(false);

	// The server makes a name-only Matrix account for the organiser and a room for
	// the event. The web app signs in with that account and joins the room.
	async function create() {
		if (!title.trim() || !displayName.trim()) {
			error = 'Enter a title and your name.';
			return;
		}
		error = '';
		creating = true;
		try {
			const created = await api.createEvent({
				title: title.trim(),
				displayName: displayName.trim(),
				encrypted: false
			});
			await start({
				userId: created.userId,
				accessToken: created.accessToken,
				deviceId: created.deviceId,
				hasPassword: false
			});
			await joinEvent(created.roomId);
			navigate('/home');
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			creating = false;
		}
	}
</script>

<div class="justify-items-center">
	<div class="flex w-100 flex-col gap-5">
		<Title title="Create an event" size="ExtraLarge" />
		{#if session.matrix}
			<!-- TODO: POST /api/events always makes a new account. It should use the signed-in one. -->
			<p>
				You're already signed in. Creating more events from the same account isn't possible yet.
			</p>
		{:else}
			<TextField text="What's happening?" />
			<SearchField bind:value={title} />

			<TextField text="Your name:" />
			<SearchField bind:value={displayName} />

			{#if error}
				<p class="color-crimson">{error}</p>
			{/if}

			<div class="flex flex-col items-center">
				<Button name="Create event" onClick={create} disabled={creating} />
			</div>
		{/if}
	</div>
</div>
