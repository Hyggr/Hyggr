<script lang="ts">
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import type { Participant } from '../lib/api.ts';
	import { eventPath } from '../lib/format.ts';
	import { joinAsGuest, joinAsYourself, loadGuests, loadInvite } from '../lib/invite.svelte.ts';
	import { goBack, navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	/** The invite link's token, from /join?token=… */
	let { token }: { token: string } = $props();

	let title = $state('');
	let guests: Participant[] = $state([]);
	let loading = $state(true);
	let failed = $state(false);
	/** The name being joined as, while it signs in. */
	let joining: string | null = $state(null);
	let error = $state('');

	// Signed in on this device as someone who isn't on the list: picking a name
	// signs them out.
	const signedInElsewhere = $derived(
		!!session.matrix && !guests.some((g) => g.userId === session.matrix?.userId)
	);

	// Loads the event's title and its names each time the page opens.
	$effect(() => {
		let cancelled = false;
		loading = true;
		failed = false;
		Promise.all([loadInvite(token), loadGuests(token)])
			.then(async ([invite, names]) => {
				// The organiser, and anyone already in the event, don't pick a name:
				// they go in with their own account, as from the invitation.
				if (await joinAsYourself(invite.roomId).catch(() => false)) {
					if (!cancelled) navigate(eventPath(invite.roomId), { replace: true });
					return;
				}
				if (cancelled) return;
				title = invite.details.title;
				guests = names;
			})
			.catch(() => {
				// Unknown or revoked link.
				if (!cancelled) failed = true;
			})
			.finally(() => {
				if (!cancelled) loading = false;
			});
		return () => (cancelled = true);
	});

	async function pick(guest: Participant) {
		if (joining) return;
		joining = guest.userId;
		error = '';
		try {
			const roomId = await joinAsGuest(token, guest.userId);
			navigate(eventPath(roomId), { replace: true });
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			joining = null;
		}
	}
</script>

<div class="flex flex-col items-center">
	<div class="flex w-full max-w-100 flex-col items-center gap-4 px-4 pt-5">
		{#if loading}
			<p class="rounded-md bg-surface p-4 text-secondary">Loading the participants…</p>
		{:else if failed}
			<p class="rounded-md bg-surface p-4">This invite link doesn't work any more.</p>
		{:else}
			<Title title="Who are you?" size="ExtraLarge" />
			<TextField text={`Pick your name to join ${title}`} />
			{#if guests.length}
				<ul class="flex w-full flex-col gap-2">
					{#each guests as g (g.userId)}
						<li>
							<Button
								variant="secondary"
								class="w-full"
								name={joining === g.userId
									? 'Joining…'
									: g.name + (g.userId === session.matrix?.userId ? ' (you)' : '')}
								disabled={!!joining}
								onClick={() => pick(g)}
							/>
						</li>
					{/each}
				</ul>
				{#if signedInElsewhere}
					<p class="text-center text-body-sm text-secondary">
						You're signed in on this device. Picking a name signs you in as that person instead.
					</p>
				{/if}
			{:else}
				<p class="rounded-md bg-surface p-4 text-secondary">
					The organiser hasn't put any names on the list yet. Ask them to add yours.
				</p>
			{/if}
			<ErrorMessage message={error} />
			<Button
				variant="mutedLink"
				name="Back"
				disabled={!!joining}
				onClick={() => goBack(`/invitation?token=${encodeURIComponent(token)}`)}
			/>
		{/if}
	</div>
</div>
