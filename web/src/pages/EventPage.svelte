<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import CirclePlusFill from '@iconify-svelte/akar-icons/circle-plus-fill';
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Location from '@iconify-svelte/akar-icons/location';
	import Send from '@iconify-svelte/akar-icons/send';
	import { tick } from 'svelte';
	import Title from '../components/title.svelte';
	import { navigate } from '../lib/router.svelte.ts';

	type Message = { id: number; sender: string; body: string; own: boolean };

	// TODO: load the event and its messages from the server / Matrix room.
	const event = {
		title: 'Movie Night',
		date: 'Sat, 31th October  at 18.30',
		location: 'A.C. Meyers Vænge 22',
		rsvp: 'Going'
	};

	const pinned = [{ sender: 'Karina', body: 'Hej med dig' }];

	let messages = $state<Message[]>([
		{ id: 1, sender: 'Mohammed', body: 'I love movies!', own: false },
		{ id: 2, sender: 'Karina', body: 'Yooooo', own: false },
		{ id: 3, sender: 'You', body: 'Hi guys', own: true }
	]);

	let draft = $state('');
	let chat: HTMLElement;

	async function send(e: SubmitEvent) {
		e.preventDefault();
		const body = draft.trim();
		if (!body) return;
		messages.push({ id: Date.now(), sender: 'You', body, own: true });
		draft = '';
		await tick();
		chat.scrollTop = chat.scrollHeight;
	}

	/** Show the sender's name only above the first of consecutive messages from them. */
	function showSender(i: number) {
		const m = messages[i];
		return !m.own && messages[i - 1]?.sender !== m.sender;
	}
</script>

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
		</p>
		<div class="flex items-center justify-between gap-2">
			<p class="flex items-center gap-2 text-lg text-secondary">
				<Location class="h-5 w-5 shrink-0 text-primary" />
				{event.location}
			</p>
			<span class="rounded-lg bg-going px-6 py-2 font-bold text-on-accent">{event.rsvp}</span>
		</div>
	</section>

	<!-- Chat -->
	<section
		class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-default bg-surface"
	>
		{#if pinned.length}
			<div class="flex items-center gap-4 border-b border-default bg-subtle px-4 py-3 text-sm">
				<span aria-hidden="true">📍</span>
				<div class="flex flex-col gap-1">
					<span class="font-bold">
						{pinned.length}
						{pinned.length === 1 ? 'pinned message' : 'pinned messages'}
					</span>
					<span>{pinned[0].sender}: {pinned[0].body}</span>
				</div>
			</div>
		{/if}

		<ol bind:this={chat} class="flex flex-1 flex-col gap-2 overflow-y-auto px-6 py-4">
			<!-- Pushes messages to the bottom while the chat is short -->
			<li class="mt-auto" aria-hidden="true"></li>
			{#each messages as message, i (message.id)}
				<li class={'flex flex-col ' + (message.own ? 'items-end' : 'items-start')}>
					{#if showSender(i)}
						<span class="mt-3 mb-1 font-bold">{message.sender}</span>
					{/if}
					<p
						class={'max-w-[80%] rounded-lg px-4 py-2 font-semibold ' +
							(message.own
								? 'mt-3 bg-accent-primary text-on-accent'
								: 'border border-default bg-canvas text-primary')}
					>
						{message.body}
					</p>
				</li>
			{/each}
		</ol>

		<form onsubmit={send} class="flex items-center gap-2 p-3">
			<button type="button" aria-label="Add attachment" class="text-secondary">
				<CirclePlusFill class="h-7 w-7" />
			</button>
			<input
				bind:value={draft}
				placeholder="Write something..."
				aria-label="Message"
				class="min-w-0 flex-1 rounded-lg border border-default bg-subtle px-3 py-2 placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary"
			/>
			<button type="submit" aria-label="Send" class="text-accent-primary">
				<Send class="h-6 w-6" />
			</button>
		</form>
	</section>
</div>
