<script lang="ts">
	import Button from '../components/button.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import { formatDate } from '../lib/format.ts';
	import { loadInvite } from '../lib/invite.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import type { EventDetails } from '../lib/matrix.svelte';

	/** The invite link's token, from /invitation?token=… */
	let { token }: { token: string } = $props();

	let event: EventDetails | null = $state(null);
	let organizerName = $state('');
	let picture: string | null = $state(null);
	let loading = $state(true);

	// Loads the event each time the page opens (or the token changes).
	$effect(() => {
		let cancelled = false;
		loading = true;
		event = null;
		loadInvite(token)
			.then((invite) => {
				if (cancelled) return;
				event = invite.details;
				organizerName = invite.organizerName;
				picture = invite.picture;
			})
			.catch(() => {
				// Unknown or revoked link: event stays null.
			})
			.finally(() => {
				if (!cancelled) loading = false;
			});
		return () => (cancelled = true);
	});
</script>

<div class="flex flex-col items-center">
	<div class="flex w-full max-w-200 flex-col items-center gap-4 px-4 pt-5">
		{#if loading}
			<p class="rounded-md bg-surface p-4 text-secondary">Loading the invitation…</p>
		{:else if !event}
			<p class="rounded-md bg-surface p-4">This invite link doesn't work any more.</p>
		{:else}
			<TextField text={`${organizerName || 'Someone'} has invited you to`} />
			<Title title={event.title} size="ExtraLarge" />
			{#if picture}
				<!-- Edge to edge on a phone (the -mx-4 undoes the column's padding), whole picture shown -->
				<img
					src={picture}
					alt={event.title}
					class="-mx-4 h-auto self-stretch sm:mx-0 sm:rounded-md"
				/>
			{:else}
				<div class="-mx-4 h-65 self-stretch bg-subtle sm:mx-0 sm:rounded-md"></div>
			{/if}
			<TextField text={formatDate(event.date)} symbol="clock-1.svg" />
			{#if event.location}
				<TextField text={event.location} symbol="Map-pin-icon.svg" />
			{/if}
			{#if event.description}
				<TextField text={event.description} />
			{/if}
			<Button
				name="Join Event"
				onClick={() => navigate(`/join?token=${encodeURIComponent(token)}`)}
			/>
		{/if}
	</div>
</div>
