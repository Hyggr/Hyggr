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

	// Signed in, the event is created for your account. Otherwise the server makes
	// a name-only account for you, and the web app signs in with it. Either way you
	// are invited to the event's room, and join it.
	async function create() {
		const signedIn = session.matrix;
		if (!title.trim() || (!signedIn && !displayName.trim())) {
			error = signedIn ? 'Enter a title.' : 'Enter a title and your name.';
			return;
		}
		error = '';
		creating = true;
		try {
			const created = await api.createEvent(
				{
					title: title.trim(),
					displayName: signedIn ? undefined : displayName.trim(),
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
		<TextField text="What's happening?" />
		<SearchField bind:value={title} />

		{#if !session.matrix}
			<TextField text="Your name:" />
			<SearchField bind:value={displayName} />
		{/if}

		{#if error}
			<p class="color-crimson">{error}</p>
		{/if}

		<div class="flex flex-col items-center">
			<Button name="Create event" onClick={create} disabled={creating} />
		</div>
	</div>
</div>
