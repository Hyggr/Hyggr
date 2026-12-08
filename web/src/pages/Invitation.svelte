<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import { eventPath, formatDate } from '../lib/format.ts';
	import { isInEvent, joinAsYourself, loadGuests, loadInvite } from '../lib/invite.svelte.ts';
	import { session } from '../lib/session.svelte.ts';
	import { navigate } from '../lib/router.svelte.ts';
	import type { EventDetails } from '../lib/matrix.svelte';
	import { eventIcon } from '../lib/eventIcons.ts';
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Location from '@iconify-svelte/akar-icons/location';

	/** The invite link's token, from /invitation?token=… */
	let { token }: { token: string } = $props();

	let event = $state<EventDetails | null>(null);
	let organizerName = $state('');
	let picture: string | null = $state(null);
	let full = $state(false);
	const Icon = $derived(eventIcon(event?.icon).icon);
	let loading = $state(true);

	// Loads the event each time the page opens (or the token changes). Someone
	// already in the event goes straight to it.
	$effect(() => {
		let cancelled = false;
		loading = true;
		event = null;
		loadInvite(token)
			.then(async (invite) => {
				if (await isInEvent(invite.roomId)) {
					if (!cancelled) navigate(eventPath(invite.roomId), { replace: true });
					return;
				}
				if (cancelled) return;
				event = invite.details;
				organizerName = invite.organizerName;
				picture = invite.picture;
				full = invite.full;
			})
			.catch(() => {
				// Unknown or revoked link: event stays null.
			})
			.finally(() => {
				if (!cancelled) loading = false;
			});
		return () => (cancelled = true);
	});

	let joining = $state(false);
	let error = $state('');
	// Everyone picks who they are from the participant list, or adds their name
	// to it. Someone signed in with their own account joins straight away when
	// there are no names to pick.
	async function join() {
		if (joining) return;
		joining = true;
		error = '';
		try {
			let joined: string | null = null;
			if (session.matrix?.hasPassword && !(await loadGuests(token)).length) {
				joined = await joinAsYourself(token);
			}
			if (joined) navigate(eventPath(joined));
			else navigate(`/join?token=${encodeURIComponent(token)}`);
		} catch (e) {
			error = errorMessage(e);
		} finally {
			joining = false;
		}
	}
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
				<!-- Edge to edge on a phone (the -mx-4 undoes the column's padding), cropped to the placeholder's size.
				     The div, not the img, takes the frame: an img doesn't stretch into negative margins. -->
				<div class="-mx-4 h-65 self-stretch overflow-hidden sm:mx-0 sm:rounded-md">
					<img src={picture} alt={event.title} class="h-full w-full object-cover" />
				</div>
			{:else}
				<div
					class="-mx-4 flex h-65 items-center justify-center self-stretch bg-subtle text-accent-primary sm:mx-0 sm:rounded-md"
				>
					<Icon class="h-24 w-24" aria-hidden="true" />
				</div>
			{/if}
			<TextField text={formatDate(event.date)} icon={Clock} />
			{#if event.location}
				<TextField text={event.location} icon={Location} />
			{/if}
			{#if event.description}
				<TextField text={event.description} />
			{/if}
			<ErrorMessage message={error} />
			{#if full}
				<p class="rounded-md bg-surface p-4 text-center">
					This event is full. Ask {organizerName || 'the organiser'} to make room.
				</p>
				<!-- Names already on the participant list don't count as new, so they can still sign in. -->
				<Button
					variant="link"
					name="Already on the guest list? Pick your name"
					onClick={() => navigate(`/join?token=${encodeURIComponent(token)}`)}
				/>
			{:else}
				<Button name={joining ? 'Joining…' : 'Join Event'} disabled={joining} onClick={join} />
			{/if}
		{/if}
	</div>
</div>
