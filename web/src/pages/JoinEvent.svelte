<script lang="ts">
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import type { Participant } from '../lib/api.ts';
	import { eventPath } from '../lib/format.ts';
	import {
		claimName,
		isInEvent,
		joinAsGuest,
		joinAsNewGuest,
		joinAsYourself,
		loadGuests,
		loadInvite
	} from '../lib/invite.svelte.ts';
	import { matrix } from '../lib/matrix.svelte.ts';
	import { goBack, navigate } from '../lib/router.svelte.ts';
	import { session } from '../lib/session.svelte.ts';

	/** The invite link's token, from /join?token=… */
	let { token }: { token: string } = $props();

	let title = $state('');
	let guests: Participant[] = $state([]);
	let loading = $state(true);
	let failed = $state(false);
	/** The user ID picked from the list, or NEW for a typed name, while it signs in. */
	let joining: string | null = $state(null);
	const NEW = 'new';
	/** The name typed by someone who isn't on the list. */
	let newName = $state('');
	let error = $state('');

	// Signed in with their own account: a picked name is claimed for it, and
	// someone not on the list joins as themselves instead of typing a name.
	const ownAccount = $derived(!!session.matrix?.hasPassword);
	const myName = $derived(matrix.displayName || session.matrix?.userId || '');

	// Signed in on this device, when the page opened, as a guest who isn't on the
	// list: joining as a name signs them out.
	let signedInElsewhere = $state(false);

	// Loads the event's title and its names each time the page opens.
	$effect(() => {
		let cancelled = false;
		loading = true;
		failed = false;
		Promise.all([loadInvite(token), loadGuests(token)])
			.then(async ([invite, names]) => {
				// Anyone already in the event doesn't pick a name.
				if (await isInEvent(invite.roomId)) {
					if (!cancelled) navigate(eventPath(invite.roomId), { replace: true });
					return;
				}
				if (cancelled) return;
				title = invite.details.title;
				guests = names;
				const me = session.matrix?.userId;
				signedInElsewhere = !!me && !names.some((g) => g.userId === me);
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

	async function join(id: string, signIn: () => Promise<string>) {
		if (joining) return;
		joining = id;
		error = '';
		try {
			navigate(eventPath(await signIn()), { replace: true });
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
			// The name can be on the list anyway, e.g. if signing in failed after the
			// server added it, or someone else added it: show it, so it can be picked.
			guests = await loadGuests(token).catch(() => guests);
			// Signing in may have got as far as switching this device to the name.
			const me = session.matrix?.userId;
			signedInElsewhere = !!me && !guests.some((g) => g.userId === me);
		} finally {
			joining = null;
		}
	}

	function pick(guest: Participant) {
		join(guest.userId, () =>
			ownAccount ? claimName(token, guest.userId) : joinAsGuest(token, guest.userId)
		);
	}

	function joinSelf() {
		join(NEW, async () => {
			const roomId = await joinAsYourself(token);
			if (!roomId) throw new Error("Couldn't join with your account. Try signing in again.");
			return roomId;
		});
	}

	function addName(e: SubmitEvent) {
		e.preventDefault();
		const name = newName.trim();
		if (!name) {
			error = 'Enter your name';
			return;
		}
		join(NEW, () => joinAsNewGuest(token, name));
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
			<TextField
				text={guests.length
					? `Pick your name to join ${title}`
					: ownAccount
						? `Join ${title}`
						: `Enter your name to join ${title}`}
			/>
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
			{/if}
			{#if ownAccount}
				<Button
					class="w-full"
					name={joining === NEW
						? 'Joining…'
						: `${guests.length ? 'Not on the list? ' : ''}Join as ${myName}`}
					disabled={!!joining}
					onClick={joinSelf}
				/>
			{:else}
				<form onsubmit={addName} class="flex w-full flex-col gap-2" novalidate>
					<InputField
						label={guests.length ? 'Not on the list? Enter your name' : 'Your name'}
						bind:value={newName}
						oninput={() => (error = '')}
						disabled={!!joining}
						maxlength={80}
						autocomplete="nickname"
					/>
					<Button
						type="submit"
						class="w-full"
						name={joining === NEW ? 'Joining…' : 'Join'}
						disabled={!!joining}
					/>
				</form>
			{/if}
			{#if signedInElsewhere && !ownAccount}
				<p class="text-center text-body-sm text-secondary">
					You're signed in on this device. Joining signs you in as that name instead.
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
