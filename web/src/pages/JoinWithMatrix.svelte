<script lang="ts">
	import Button from '../components/button.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import { errorMessage } from '../lib/errors.ts';
	import { loadInvite } from '../lib/invite.svelte.ts';
	import { joinFromOtherServer, type OtherServerJoin } from '../lib/otherServer.ts';
	import { goBack } from '../lib/router.svelte.ts';

	/** The invite link's token, from /join/matrix?token=… */
	let { token }: { token: string } = $props();

	let title = $state('');
	let loading = $state(true);
	let failed = $state(false);
	let matrixId = $state('');
	let password = $state('');
	let joining = $state(false);
	let error = $state('');
	let joined: OtherServerJoin | null = $state(null);

	$effect(() => {
		let cancelled = false;
		loading = true;
		failed = false;
		loadInvite(token)
			.then((invite) => {
				if (!cancelled) title = invite.details.title;
			})
			.catch(() => {
				if (!cancelled) failed = true;
			})
			.finally(() => {
				if (!cancelled) loading = false;
			});
		return () => (cancelled = true);
	});

	async function join(e: SubmitEvent) {
		e.preventDefault();
		if (joining) return;
		if (!matrixId.trim() || !password) {
			error = 'Enter your Matrix ID and password.';
			return;
		}
		joining = true;
		error = '';
		try {
			joined = await joinFromOtherServer(token, matrixId, password);
			password = '';
		} catch (e) {
			error = errorMessage(e);
		} finally {
			joining = false;
		}
	}
</script>

<div class="flex flex-col items-center">
	<div class="flex w-full max-w-100 flex-col items-center gap-4 px-4 pt-5">
		{#if loading}
			<p class="rounded-md bg-surface p-4 text-secondary">Loading the invitation…</p>
		{:else if failed}
			<p class="rounded-md bg-surface p-4">This invite link doesn't work any more.</p>
		{:else if joined}
			<Title title="You've joined" size="ExtraLarge" />
			<TextField text={`You're in ${title} as ${joined.userId}. Open it in your Matrix app.`} />
			<a
				href={joined.link}
				target="_blank"
				rel="noopener noreferrer"
				class="rounded-md bg-accent-primary px-5 py-2 text-label text-on-accent"
			>
				Open in your Matrix app
			</a>
		{:else}
			<Title title="Join with Matrix" size="ExtraLarge" />
			<TextField
				text={`Have an account on another Matrix server, like another Hyggr? Join ${title} with it, then find the event in your own Matrix app.`}
			/>
			<form onsubmit={join} class="flex w-full flex-col gap-3" novalidate>
				<InputField
					label="Matrix ID"
					placeholder="@you:example.org"
					bind:value={matrixId}
					oninput={() => (error = '')}
					disabled={joining}
					autocomplete="username"
					autocapitalize="none"
					spellcheck={false}
				/>
				<InputField
					label="Password"
					type="password"
					bind:value={password}
					oninput={() => (error = '')}
					disabled={joining}
					autocomplete="current-password"
					hint="Hyggr signs in to your server only to join, then signs out again. Your password isn't sent to Hyggr's server."
				/>
				<ErrorMessage message={error} />
				<Button
					type="submit"
					class="w-full"
					name={joining ? 'Joining…' : 'Join'}
					disabled={joining}
				/>
			</form>
		{/if}
		<Button
			variant="mutedLink"
			name="Back"
			disabled={joining}
			onClick={() => goBack(`/join?token=${encodeURIComponent(token)}`)}
		/>
	</div>
</div>
