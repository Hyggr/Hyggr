<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Check from '@iconify-svelte/akar-icons/check';
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Copy from '@iconify-svelte/akar-icons/copy';
	import Location from '@iconify-svelte/akar-icons/location';
	import Send from '@iconify-svelte/akar-icons/send';
	import StatisticUp from '@iconify-svelte/akar-icons/statistic-up';
	import { tick } from 'svelte';
	import Button from '../components/button.svelte';
	import ChatActions, { type ChatAction } from '../components/chatActions.svelte';
	import ChatMessage from '../components/chatMessage.svelte';
	import CreatePoll from '../components/createPoll.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import InputField from '../components/inputField.svelte';
	import PinnedMessages from '../components/pinnedMessages.svelte';
	import RSVPBadge, { RSVP_LABELS } from '../components/RSVPBadge.svelte';
	import RsvpPicker from '../components/rsvpPicker.svelte';
	import Title from '../components/title.svelte';
	import {
		answer,
		loadOlder,
		openEventRoom,
		pictureUrl,
		resendMessage,
		sendMessage,
		setMyName,
		setPicture,
		setPinned,
		type Answer,
		type EventRoom
	} from '../lib/eventRoom.svelte.ts';
	import { formatDate } from '../lib/format.ts';
	import { joinEvent, matrix } from '../lib/matrix.svelte.ts';
	import { endPoll, startPoll, votePoll } from '../lib/polls.ts';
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

	let expanded = $state(false);
	let draft = $state('');
	let error = $state('');
	let busy = $state(false);
	let chat = $state<HTMLElement>();
	let createPoll = $state<CreatePoll>();
	// What the + in the chat offers. A location pin, a route or a doodle go here too.
	const actions: ChatAction[] = [
		{
			label: 'Poll',
			icon: StatisticUp,
			onSelect: () => createPoll?.open()
		}
	];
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
		if (chat.scrollTop < 40 && room.hasOlder && !room.loadingOlder && !jumping) older();
	}

	async function older() {
		if (!room || !chat) return;
		// Keep the same messages in view as older ones are added above.
		const fromBottom = chat.scrollHeight - chat.scrollTop;
		await run(() => loadOlder(room!, roomId));
		await tick();
		chat.scrollTop = chat.scrollHeight - fromBottom;
	}

	// Jumping to a pinned message: scroll it to the middle of the chat and
	// outline it for a moment. Older pins may not be loaded yet, so load older
	// messages until it turns up, up to a limit.
	const JUMP_PAGES = 10;
	let highlighted = $state<string | null>(null);
	let highlightTimer: ReturnType<typeof setTimeout> | undefined;
	// While the jump scrolls, don't load older messages on reaching the top:
	// they would shift the chat and stop the scroll short.
	let jumping = false;
	let jumpTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => {
		clearTimeout(highlightTimer);
		clearTimeout(jumpTimer);
	});

	async function jumpTo(id: string) {
		if (!chat || !room) return;
		const find = () =>
			[...chat!.querySelectorAll<HTMLElement>('[data-message-id]')].find(
				(el) => el.dataset.messageId === id
			);
		let el = find();
		for (let i = 0; !el && room.hasOlder && i < JUMP_PAGES; i++) {
			await older();
			el = find();
		}
		if (!el) {
			error = 'That message is too far back in the chat to show.';
			return;
		}
		const c = chat.getBoundingClientRect();
		const m = el.getBoundingClientRect();
		jumping = true;
		clearTimeout(jumpTimer);
		jumpTimer = setTimeout(() => (jumping = false), 1000);
		chat.scrollTo({
			top: chat.scrollTop + m.top - c.top - (chat.clientHeight - m.height) / 2,
			behavior: 'smooth'
		});
		highlighted = id;
		clearTimeout(highlightTimer);
		highlightTimer = setTimeout(() => (highlighted = null), 2000);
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

	// The event's picture, loaded with the access token (see pictureUrl).
	let picture = $state<string | null>(null);
	$effect(() => {
		const mxc = room?.picture;
		picture = null;
		if (!mxc) return;
		let current = true;
		pictureUrl(mxc, 800, 400)
			.then((url) => current && (picture = url))
			.catch(() => {});
		return () => (current = false);
	});

	let pictureInput = $state<HTMLInputElement>();
	async function changePicture() {
		const file = pictureInput?.files?.[0];
		if (!file) return;
		busy = true;
		await run(() => setPicture(roomId, file));
		busy = false;
		pictureInput!.value = '';
	}

	// "Your name": edited locally, saved on Enter or when leaving the field.
	let name = $state('');
	let nameSaved = $state(false);
	$effect(() => {
		// Follow the stored name until the user starts typing.
		if (room && document.activeElement?.id !== 'your-name') name = room.myName;
	});
	async function saveName(e?: SubmitEvent) {
		e?.preventDefault();
		if (!room || name.trim() === room.myName) return;
		nameSaved = false;
		await run(async () => {
			await setMyName(name);
			nameSaved = true;
		});
	}

	// The event's invite link, from the Hyggr server. Null until it has loaded,
	// or if the event has none.
	const inviteLink = $derived(room?.inviteLink ?? null);
	let copied = $state(false);
	let copiedTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => clearTimeout(copiedTimer));
	async function copyInvite() {
		if (!inviteLink) return;
		await run(async () => {
			await navigator.clipboard.writeText(inviteLink);
			copied = true;
			clearTimeout(copiedTimer);
			copiedTimer = setTimeout(() => (copied = false), 2000);
		});
	}

	/** Show the sender's name only above the first of consecutive messages from them. */
	function showSender(i: number) {
		const m = messages[i];
		return !m.own && messages[i - 1]?.senderId !== m.senderId;
	}
</script>

<div class="mx-auto flex h-[calc(100dvh-6rem)] max-w-md flex-col gap-4 px-3 pb-3">
	{#snippet back()}
		<Button variant="icon" onClick={() => navigate('/home')} ariaLabel="Back to home">
			<ChevronLeft class="h-6 w-6" />
		</Button>
	{/snippet}

	{#if !signedIn}
		{@render back()}
		<p class="rounded-md bg-surface p-4">
			<a href="/" class="font-bold text-accent-primary underline">Sign in</a> to see this event.
		</p>
	{:else if !room || room.status === 'loading'}
		{@render back()}
		<p class="rounded-md bg-surface p-4 text-secondary">Loading the event…</p>
	{:else if room.status === 'missing' || !details}
		{@render back()}
		<p class="rounded-md bg-surface p-4">
			This event doesn't exist, or you haven't been invited to it.
		</p>
	{:else}
		<!-- Event summary. Tap to see the description and who's coming. -->
		<section
			class={'flex shrink-0 flex-col gap-2 rounded-md bg-surface ' +
				(expanded ? 'px-3 pb-3' : 'p-3')}
		>
			{#if expanded}
				<div class="relative -mx-3 mb-1 shrink-0">
					{#if picture}
						<img src={picture} alt="" class="h-32 w-full rounded-t-md object-cover" />
					{:else}
						<div class="h-16 w-full rounded-t-md bg-subtle"></div>
					{/if}
					{#if room.canChangePicture}
						<label
							class="absolute right-2 bottom-2 cursor-pointer rounded-md border border-default bg-surface/90 px-3 py-1 text-label-sm focus-within:outline-2 focus-within:outline-accent-primary"
						>
							{picture ? 'Change picture' : 'Add a picture'}
							<input
								bind:this={pictureInput}
								type="file"
								accept="image/*"
								disabled={busy}
								onchange={changePicture}
								class="sr-only"
							/>
						</label>
					{/if}
				</div>
			{/if}
			<div class="flex items-center gap-2">
				{@render back()}
				<button
					onclick={() => (expanded = !expanded)}
					aria-expanded={expanded}
					class="min-w-0 text-left"
				>
					<Title title={details.title} size="ExtraLarge" />
				</button>
			</div>
			<button
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				tabindex="-1"
				class="flex flex-col gap-2 text-left"
			>
				<span class="flex items-center gap-2 text-body-lg text-secondary">
					<Clock class="h-5 w-5 shrink-0 text-primary" />
					{formatDate(details.date)}
				</span>
			</button>
			<div class="flex items-center justify-between gap-2">
				<span class="flex items-center gap-2 text-body-lg text-secondary">
					<Location class="h-5 w-5 shrink-0 text-primary" />
					{details.location || 'Place not decided yet'}
				</span>
				{#if room.membership === 'join' && !expanded}
					<button onclick={() => (expanded = true)} aria-label="Change your answer">
						{#if room.myRsvp}
							<RSVPBadge status={room.myRsvp.status} />
						{:else}
							<span class="rounded-full border border-default px-4 text-label-sm"> Answer </span>
						{/if}
					</button>
				{/if}
			</div>

			{#if room.membership === 'invite'}
				<div class="mt-2 flex justify-center">
					<Button name="Join event" onClick={join} disabled={busy} />
				</div>
			{:else if expanded}
				<div class="mt-2 flex flex-col gap-3 rounded-md border border-default bg-subtle p-2">
					{#if room.rsvps.length}
						<ul class="flex flex-col gap-1 px-2 pt-2 text-secondary">
							{#each room.rsvps as r (r.userId)}
								<li>
									{r.name}{r.userId === room.myRsvp?.userId ? ' (You)' : ''}
									is {RSVP_LABELS[r.status]}
									{#if r.outdated}<span class="text-body-sm italic">(before the plan changed)</span
										>{/if}
								</li>
							{/each}
						</ul>
					{:else}
						<p class="px-2 pt-2 text-secondary">Nobody has answered yet.</p>
					{/if}
					<RsvpPicker selected={room.myRsvp?.status ?? null} onChoose={choose} disabled={busy} />
				</div>
				{#if details.description}
					<p class="px-4 pt-2 whitespace-pre-line">{details.description}</p>
				{/if}
				<form onsubmit={saveName} class="flex flex-col gap-2 px-2 pt-2">
					<InputField
						label="Your name"
						bold
						id="your-name"
						bind:value={name}
						onblur={() => saveName()}
						oninput={() => (nameSaved = false)}
						maxlength={80}
						autocomplete="nickname"
						class="w-1/2 min-w-40"
					/>
					{#if nameSaved}
						<span class="text-body-sm text-going"
							>Saved. Your name is changed in all your events.</span
						>
					{/if}
				</form>
				{#if inviteLink}
					<div class="flex items-end gap-2 px-2 pt-2">
						<InputField
							label="Invite link"
							bold
							readonly
							value={inviteLink}
							onfocus={(e) => e.currentTarget.select()}
							class="min-w-0 flex-1"
						/>
						<Button
							variant="secondary"
							onClick={copyInvite}
							ariaLabel={copied ? 'Invite link copied' : 'Copy invite link'}
							class="shrink-0 py-2.5"
						>
							{#if copied}
								<Check class="h-5 w-5 text-going" /> Copied
							{:else}
								<Copy class="h-5 w-5" /> Copy
							{/if}
						</Button>
					</div>
				{/if}
			{:else if going}
				<p class="text-body-sm text-secondary">{going} going</p>
			{/if}
		</section>

		<ErrorMessage message={error} />

		{#if room.membership === 'join'}
			<!-- Chat -->
			<section
				class="flex min-h-64 flex-1 flex-col overflow-hidden rounded-md border border-default bg-surface"
			>
				<PinnedMessages
					pinned={room.pinned}
					onJump={jumpTo}
					onUnpin={room.canPin ? (id) => run(() => setPinned(roomId, id, false)) : undefined}
				/>

				<ol
					bind:this={chat}
					onscroll={onScroll}
					class="flex flex-1 flex-col gap-2 overflow-y-auto px-6 py-4"
					aria-label="Messages"
				>
					<!-- Pushes messages to the bottom while the chat is short -->
					<li class="mt-auto" aria-hidden="true"></li>
					{#if room.loadingOlder}
						<li class="text-center text-body-sm text-secondary">Loading older messages…</li>
					{:else if !messages.length}
						<li class="text-center text-secondary">No messages yet. Say hi!</li>
					{/if}
					{#each messages as message, i (message.id)}
						<ChatMessage
							{message}
							showSender={showSender(i)}
							highlighted={highlighted === message.id}
							onRetry={() => run(() => resendMessage(roomId, message.id))}
							onTogglePin={room.canPin
								? () => run(() => setPinned(roomId, message.id, !message.pinned))
								: undefined}
							onVote={(answerId) => run(() => votePoll(roomId, message.id, answerId))}
							onEndPoll={() => run(() => endPoll(roomId, message.id))}
						/>
					{/each}
				</ol>

				<form onsubmit={send} class="flex items-center gap-2 p-3">
					<ChatActions {actions} />
					<input
						bind:value={draft}
						placeholder="Write something..."
						aria-label="Message"
						maxlength="4000"
						class="min-w-0 flex-1 rounded-md border border-default bg-subtle px-3 py-2 text-body placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary"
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
			<CreatePoll
				bind:this={createPoll}
				onCreate={async (question, answers) => {
					atBottom = true;
					await startPoll(roomId, question, answers);
				}}
			/>
		{/if}
	{/if}
</div>
