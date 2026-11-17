<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import CirclePlusFill from '@iconify-svelte/akar-icons/circle-plus-fill';
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Location from '@iconify-svelte/akar-icons/location';
	import Send from '@iconify-svelte/akar-icons/send';
	import { tick } from 'svelte';
	import RSVPBadge from '../components/RSVPBadge.svelte';
	import Title from '../components/title.svelte';
<<<<<<< Updated upstream
=======
	import {
		ANSWERS,
		answer,
		loadOlder,
		openEventRoom,
		resendMessage,
		sendMessage,
		type Answer,
		type EventRoom
	} from '../lib/eventRoom.svelte.ts';
	import { formatDate, formatTime } from '../lib/format.ts';
	import { joinEvent, matrix } from '../lib/matrix.svelte.ts';
>>>>>>> Stashed changes
	import { navigate } from '../lib/router.svelte.ts';

	let { roomId }: { roomId: string } = $props();

	let room = $state<EventRoom | null>(null);
	let signedIn = $derived(matrix.status !== 'signedOut');

	// Follow the room while signed in. The client starts after the page mounts on
	// a reload, so this reopens once it's there.
	$effect(() => {
		if (!signedIn) {
			room = null;
			return;
		}
		const opened = openEventRoom(roomId);
		room = opened.room;
		return opened.close;
	});

	const labels: Record<Answer, string> = { going: 'Going', maybe: 'Maybe', 'cant-go': "Can't Go" };
	// Outlined buttons per answer; the chosen one is filled.
	const answerStyles: Record<Answer, { idle: string; chosen: string }> = {
		going: { idle: 'border-going text-going', chosen: 'border-going bg-going text-on-accent' },
		maybe: { idle: 'border-maybe text-maybe', chosen: 'border-maybe bg-maybe text-on-accent' },
		'cant-go': {
			idle: 'border-cant-go text-cant-go',
			chosen: 'border-cant-go bg-cant-go text-on-accent'
		}
	};

	let expanded = $state(false);
	let draft = $state('');
	let error = $state('');
	let busy = $state(false);
	let chat = $state<HTMLElement>();
	// Stick to the newest message unless the user has scrolled up to read.
	let atBottom = true;

	const details = $derived(room?.details ?? null);
	const messages = $derived(room?.messages ?? []);
	const going = $derived(room?.rsvps.filter((r) => r.status === 'going').length ?? 0);

	$effect(() => {
		void messages.length;
		if (!atBottom || !chat) return;
		tick().then(() => chat && (chat.scrollTop = chat.scrollHeight));
	});

	function onScroll() {
		if (!chat || !room) return;
		atBottom = chat.scrollHeight - chat.scrollTop - chat.clientHeight < 40;
		if (chat.scrollTop < 40 && room.hasOlder && !room.loadingOlder) older();
	}

	async function older() {
		if (!room || !chat) return;
		// Keep the same messages in view as older ones are added above.
		const fromBottom = chat.scrollHeight - chat.scrollTop;
		await run(() => loadOlder(room!, roomId));
		await tick();
		chat.scrollTop = chat.scrollHeight - fromBottom;
	}

	async function run(action: () => Promise<void>) {
		error = '';
		try {
			await action();
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	}

	async function send(e: SubmitEvent) {
		e.preventDefault();
		const body = draft.trim();
		if (!body) return;
		draft = '';
		atBottom = true;
		// The message shows up at once as "sending"; a failure is shown on it.
		await run(() => sendMessage(roomId, body)).catch(() => {});
	}

	async function choose(status: Answer) {
		if (!details || busy || room?.myRsvp?.status === status) return;
		busy = true;
		await run(() => answer(roomId, status, details.version ?? 0));
		busy = false;
	}

	async function join() {
		busy = true;
		await run(() => joinEvent(roomId));
		busy = false;
	}

	/** Show the sender's name only above the first of consecutive messages from them. */
	function showSender(i: number) {
		const m = messages[i];
		return !m.own && messages[i - 1]?.senderId !== m.senderId;
	}
</script>

<<<<<<< Updated upstream
<div class="mx-auto flex h-[calc(100dvh-6rem)] max-w-md flex-col gap-4 px-3 pb-3">
	<!-- Event summary -->
	<section class="flex flex-col gap-2 rounded-xl bg-surface p-3">
		<div class="flex items-center gap-2">
			<button
				onclick={() => navigate('/home')}
				aria-label="Back to home"
				class="rounded-lg p-1 text-primary hover:bg-subtle"
			>
				<ChevronLeft class="h-6 w-6" />
			</button>
			<Title title={event.title} size="ExtraLarge" />
		</div>
		<p class="flex items-center gap-2 text-lg text-secondary">
			<Clock class="h-5 w-5 shrink-0 text-primary" />
			{event.date}
=======
<div class="mx-auto flex h-[calc(100dvh-8rem)] max-w-md flex-col gap-4 px-3 pb-3">
	<button
		onclick={() => (history.length > 1 ? history.back() : navigate('/home'))}
		aria-label="Back"
		class="w-fit rounded-lg p-1 text-primary hover:bg-subtle"
	>
		<ChevronLeft class="h-6 w-6" />
	</button>

	{#if !signedIn}
		<p class="rounded-xl bg-surface p-4">
			<a href="/" class="font-bold text-accent-primary underline">Sign in</a> to see this event.
>>>>>>> Stashed changes
		</p>
	{:else if !room || room.status === 'loading'}
		<p class="rounded-xl bg-surface p-4 text-secondary">Loading the event…</p>
	{:else if room.status === 'missing' || !details}
		<p class="rounded-xl bg-surface p-4">
			This event doesn't exist, or you haven't been invited to it.
		</p>
	{:else}
		<!-- Event summary. Tap to see the description and who's coming. -->
		<section
			class={'flex flex-col gap-2 overflow-y-auto rounded-xl bg-surface p-3 ' +
				(expanded ? 'max-h-[60%] shrink-0' : '')}
		>
			<button
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				class="flex flex-col gap-2 text-left"
			>
				<Title title={details.title} size="ExtraLarge" />
				<span class="flex items-center gap-2 text-lg text-secondary">
					<Clock class="h-5 w-5 shrink-0 text-primary" />
					{formatDate(details.date)}
				</span>
			</button>
			<div class="flex items-center justify-between gap-2">
				<span class="flex items-center gap-2 text-lg text-secondary">
					<Location class="h-5 w-5 shrink-0 text-primary" />
					{details.location || 'Place not decided yet'}
				</span>
				{#if room.membership === 'join' && !expanded}
					<button onclick={() => (expanded = true)} aria-label="Change your answer">
						{#if room.myRsvp}
							<RSVPBadge status={room.myRsvp.status} />
						{:else}
							<span class="rounded-full border border-default px-4 text-sm font-semibold">
								Answer
							</span>
						{/if}
					</button>
				{/if}
			</div>

			{#if room.membership === 'invite'}
				<button
					onclick={join}
					disabled={busy}
					class="mt-2 rounded-lg bg-accent-primary py-2 font-bold text-on-accent disabled:opacity-60"
				>
					Join event
				</button>
			{:else if expanded}
				<div class="mt-2 flex flex-col gap-3 rounded-xl border border-default bg-subtle p-2">
					{#if room.rsvps.length}
						<ul class="flex flex-col gap-1 px-2 pt-2 text-secondary">
							{#each room.rsvps as r (r.userId)}
								<li>
									{r.name}{r.userId === room.myRsvp?.userId ? ' (You)' : ''}
									is {labels[r.status]}
									{#if r.outdated}<span class="text-sm italic">(before the plan changed)</span>{/if}
								</li>
							{/each}
						</ul>
					{:else}
						<p class="px-2 pt-2 text-secondary">Nobody has answered yet.</p>
					{/if}
					<div class="grid grid-cols-3 gap-2" role="group" aria-label="Your answer">
						{#each ANSWERS as a (a)}
							{@const chosen = room.myRsvp?.status === a}
							<button
								onclick={() => choose(a)}
								disabled={busy}
								aria-pressed={chosen}
								class={'rounded-lg border-2 py-2 font-bold disabled:opacity-60 ' +
									(chosen ? answerStyles[a].chosen : answerStyles[a].idle)}
							>
								{labels[a]}
							</button>
						{/each}
					</div>
				</div>
				{#if details.description}
					<p class="px-2 whitespace-pre-line">{details.description}</p>
				{/if}
			{:else if going}
				<p class="text-sm text-secondary">{going} going</p>
			{/if}
		</section>

		{#if error}
			<p role="alert" class="rounded-lg bg-cant-go/10 px-3 py-2 text-sm text-cant-go">{error}</p>
		{/if}

		{#if room.membership === 'join'}
			<!-- Chat -->
			<section
				class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-default bg-surface"
			>
				{#if room.pinned.length}
					<div class="flex items-center gap-4 border-b border-default bg-subtle px-4 py-3 text-sm">
						<span aria-hidden="true">📍</span>
						<div class="flex min-w-0 flex-col gap-1">
							<span class="font-bold">
								{room.pinned.length}
								{room.pinned.length === 1 ? 'pinned message' : 'pinned messages'}
							</span>
							<span class="truncate">{room.pinned[0].senderName}: {room.pinned[0].body}</span>
						</div>
					</div>
				{/if}

				<ol
					bind:this={chat}
					onscroll={onScroll}
					class="flex flex-1 flex-col gap-2 overflow-y-auto px-6 py-4"
					aria-label="Messages"
				>
					<!-- Pushes messages to the bottom while the chat is short -->
					<li class="mt-auto" aria-hidden="true"></li>
					{#if room.loadingOlder}
						<li class="text-center text-sm text-secondary">Loading older messages…</li>
					{:else if !messages.length}
						<li class="text-center text-secondary">No messages yet. Say hi!</li>
					{/if}
					{#each messages as message, i (message.id)}
						<li class={'flex flex-col ' + (message.own ? 'items-end' : 'items-start')}>
							{#if showSender(i)}
								<span class="mt-3 mb-1 font-bold">{message.senderName}</span>
							{/if}
							<p
								title={formatTime(message.ts)}
								class={'max-w-[80%] rounded-lg px-4 py-2 font-semibold break-words whitespace-pre-line ' +
									(message.own
										? 'bg-accent-primary text-on-accent'
										: 'border border-default bg-canvas text-primary') +
									(message.state === 'sending' ? ' opacity-60' : '')}
							>
								{message.body}
							</p>
							{#if message.state === 'failed'}
								<button
									onclick={() => run(() => resendMessage(roomId, message.id))}
									class="mt-1 text-xs text-cant-go underline"
								>
									Not sent. Tap to retry
								</button>
							{/if}
						</li>
					{/each}
				</ol>

				<form onsubmit={send} class="flex items-center gap-2 p-3">
					<!-- TODO: attachments, polls -->
					<button type="button" disabled aria-label="Add attachment" class="text-secondary">
						<CirclePlusFill class="h-7 w-7" />
					</button>
					<input
						bind:value={draft}
						placeholder="Write something..."
						aria-label="Message"
						maxlength="4000"
						class="min-w-0 flex-1 rounded-lg border border-default bg-subtle px-3 py-2 placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary"
					/>
					<button
						type="submit"
						disabled={!draft.trim()}
						aria-label="Send"
						class="text-accent-primary disabled:opacity-40"
					>
						<Send class="h-6 w-6" />
					</button>
				</form>
			</section>
		{/if}
	{/if}
</div>
