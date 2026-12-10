<!--
	The design board: colors, type, radius and components on one page, each
	component in the light and the dark theme side by side. The tokens are read
	from app.css; the
	component samples are written below, so add one when you add a component
	(the board lists the ones it doesn't show yet).
-->
<script lang="ts">
	import { UserError } from '../lib/errors.ts';
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import Moon from '@iconify-svelte/akar-icons/moon';
	import Sun from '@iconify-svelte/akar-icons/sun';
	import type { Snippet } from 'svelte';
	import Avatar from '../components/avatar.svelte';
	import Button from '../components/button.svelte';
	import ChatMessage from '../components/chatMessage.svelte';
	import Checkbox from '../components/checkbox.svelte';
	import DateTimeField from '../components/dateTimeField.svelte';
	import VerifyDevice from '../components/verifyDevice.svelte';
	import RecoveryKey from '../components/recoveryKey.svelte';
	import EditEvent from '../components/editEvent.svelte';
	import ErrorMessage from '../components/errorMessage.svelte';
	import EventCard from '../components/eventCard.svelte';
	import EventChat from '../components/eventChat.svelte';
	import EventList from '../components/eventList.svelte';
	import EventPicture from '../components/eventPicture.svelte';
	import IconPicker from '../components/iconPicker.svelte';
	import IntegerField from '../components/integerField.svelte';
	import EventPinned from '../components/eventPinned.svelte';
	import EventRsvps from '../components/eventRsvps.svelte';
	import EventSummary from '../components/eventSummary.svelte';
	import InviteLink from '../components/inviteLink.svelte';
	import MessageComposer from '../components/messageComposer.svelte';
	import InputField from '../components/inputField.svelte';
	import SelectField from '../components/selectField.svelte';
	import ChatPoll from '../components/chatPoll.svelte';
	import PinnedList from '../components/pinnedList.svelte';
	import PluginMessage from '../components/pluginMessage.svelte';
	import Tabs from '../components/tabs.svelte';
	import Poll from '../components/poll.svelte';
	import CreatePoll from '../components/createPoll.svelte';
	import Sheet from '../components/sheet.svelte';
	import ChatActions from '../components/chatActions.svelte';
	import AlignLeft from '@iconify-svelte/akar-icons/align-left';
	import RSVPBadge, { type RSVPStatus } from '../components/RSVPBadge.svelte';
	import RsvpPicker from '../components/rsvpPicker.svelte';
	import ParticipantName from '../components/participantName.svelte';
	import CirclePlus from '@iconify-svelte/akar-icons/circle-plus';
	import Clock from '@iconify-svelte/akar-icons/clock';
	import rushHour from '../../static/rush_hour_2.jpg';
	import SearchField from '../components/searchField.svelte';
	import SpinWheel from '../components/spinWheel.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
	import type {
		Answer,
		ChatMessage as Message,
		EventRoom,
		Rsvp,
		ReportErrors
	} from '../lib/eventRoom.svelte.ts';
	import type { EventDetails } from '../lib/matrix.svelte.ts';
	import { SeenPins } from '../lib/seenPins.svelte.ts';
	import { theme, toggleTheme } from '../lib/theme.svelte.ts';
	import { groups, hex, hues, radii, textStyles } from './tokens.ts';

	// Components shown below. Any other file in components/ is listed as missing.
	const SHOWN = [
		'avatar',
		'button',
		'chatActions',
		'chatMessage',
		'chatPoll',
		'checkbox',
		'dateTimeField',
		'editEvent',
		'createPoll',
		'errorMessage',
		'eventCard',
		'eventChat',
		'eventPicture',
		'eventPinned',
		'eventRsvps',
		'eventSummary',
		'iconPicker',
		'integerField',
		'inviteLink',
		'messageComposer',
		'eventList',
		'inputField',
		'selectField',
		'pinnedList',
		'pluginMessage',
		'poll',
		'recoveryKey',
		'participantName',
		'RSVPBadge',
		'rsvpPicker',
		'searchField',
		'sheet',
		'spinWheel',
		'tabs',
		'textField',
		'title',
		'verifyDevice'
	];
	const NOT_SHOWN: Record<string, string> = {
		header: 'needs a signed-in session'
	};
	const missing = Object.keys(import.meta.glob('../components/*.svelte'))
		.map((p) => p.replace(/^.*\/|\.svelte$/g, ''))
		.filter((name) => !SHOWN.includes(name));

	// Type: a text style shown through its CSS variables, as the class names
	// are built at runtime (Tailwind only generates classes it finds in the code).
	const textStyle = (name: string, heading: boolean) =>
		[
			`font-family: var(${heading ? '--font-display' : '--font-sans'})`,
			`font-size: var(--text-${name})`,
			`line-height: var(--text-${name}--line-height, normal)`,
			`letter-spacing: var(--text-${name}--letter-spacing, normal)`,
			`font-weight: var(--text-${name}--font-weight, 400)`
		].join('; ');
	const textGroups = [...new Set(textStyles.map((t) => t.group))];

	// Sample data.
	const now = Date.now();
	const message = (m: Partial<Message> & { body: string }): Message => ({
		id: crypto.randomUUID(),
		senderId: '@anna:localhost',
		senderName: 'Anna',
		ts: now - 5 * 60_000,
		localTs: now - 5 * 60_000,
		own: false,
		state: 'sent',
		pinned: false,
		...m
	});
	let messages = $state<Message[]>([
		message({ body: 'Address is Vestergade 12, 3rd floor.', pinned: true }),
		message({ body: 'Ring the bell marked "Hansen".' }),
		message({ body: 'Bring your own drinks!', own: true, senderName: 'You' }),
		message({ body: 'Still sending…', own: true, state: 'sending' }),
		message({ body: "Couldn't send this one", own: true, state: 'failed' }),
		message({
			body: 'Which day?',
			poll: {
				question: 'Which day?',
				answers: [
					{ id: 'fri', text: 'Friday' },
					{ id: 'sat', text: 'Saturday' }
				],
				maxSelections: 1,
				votes: [2, 1],
				voters: 3,
				mine: [],
				ended: false,
				canEnd: false,
				canAddAnswer: false
			}
		}),
		message({
			body: 'Pizza or sushi?',
			own: true,
			senderName: 'You',
			poll: {
				question: 'Pizza or sushi?',
				answers: [
					{ id: 'pizza', text: 'Pizza' },
					{ id: 'sushi', text: 'Sushi' }
				],
				maxSelections: 1,
				votes: [1, 3],
				voters: 4,
				mine: [1],
				ended: false,
				canEnd: true,
				canAddAnswer: true
			}
		})
	]);
	const endPoll = (id: string) => {
		const m = messages.find((m) => m.id === id);
		if (m?.poll) m.poll = { ...m.poll, ended: true, canEnd: false, canAddAnswer: false };
	};
	let createPoll = $state<CreatePoll>();
	let sampleSheet = $state<Sheet>();
	let busySheet = $state<Sheet>();
	const togglePin = (id: string) => {
		const m = messages.find((m) => m.id === id);
		if (m) m.pinned = !m.pinned;
	};

	const samplePoll = {
		question: 'Which movie?',
		answers: [
			{ id: 'dune', text: 'Dune' },
			{ id: 'up', text: 'Up' },
			{ id: 'alien', text: 'Alien' }
		],
		maxSelections: 3,
		votes: [1, 3, 2],
		voters: 4,
		mine: [1, 2],
		ended: false,
		canEnd: false,
		canAddAnswer: false
	};
	let pins = $state<Message[]>([
		message({
			body: 'Which movie?',
			senderName: 'Bo',
			ts: now - 60_000,
			pinned: true,
			poll: samplePoll
		}),
		message({ body: 'Meet at the station at 18:00.', ts: now - 3_600_000, pinned: true }),
		message({
			body: "🔒 A message you can't read",
			ts: now - 7_200_000,
			pinned: true,
			undecryptable: true
		}),
		message({ body: 'Vestergade 12, 3rd floor.', ts: now - 86_400_000, pinned: true })
	]);
	let selectedTab = $state('chat');

	// The scheme and state of the open edit pop-up.
	let editing = $state<string | null>(null);
	let samplePicture = $state<string | null>(null);

	const EDIT_DETAILS = {
		title: 'Movie night',
		description: 'Bring snacks!',
		date: '2026-12-04T19:00',
		location: 'Vestergade 12'
	};

	let rsvp = $state<Answer | null>('maybe');
	let inputValue = $state('Movie night');
	let checked = $state(true);
	const STATUSES: RSVPStatus[] = ['going', 'maybe', 'cant-go', 'went', 'didnt-go'];
	// A sample event room for the event page's parts. Their actions need a
	// signed-in Matrix client, so here they do nothing (ignoreErrors drops the error).
	const ignoreErrors: ReportErrors = async (action) => {
		try {
			await action();
		} catch {
			// No Matrix client on the board.
		}
	};
	const sampleDetails: EventDetails = {
		title: 'Movie night',
		description: 'Bring snacks!\nWe start the film at 19:30.',
		date: '2026-12-04T19:00',
		endDate: null,
		location: "Anna's place",
		finalized: false,
		version: 1,
		organizer: '@anna:localhost'
	};
	const sampleRsvps: Rsvp[] = [
		{ userId: '@anna:localhost', name: 'Anna', status: 'going', outdated: false },
		{ userId: '@you:localhost', name: 'You', status: 'maybe', outdated: false },
		{ userId: '@bo:localhost', name: 'Bo', status: 'cant-go', outdated: true }
	];
	// The same message in the chat and pinned, so Jump to message finds it.
	const samplePin = message({ body: 'Starting at 19:30 sharp.', pinned: true });
	const sampleRoom: EventRoom = {
		status: 'ready',
		membership: 'join',
		details: sampleDetails,
		messages: [
			message({
				body: "changed the date to Fri, 4 December at 19:00 and the place to Anna's place",
				change: { date: '2026-12-04T19:00', location: "Anna's place" }
			}),
			message({ body: 'Who brings popcorn?' }),
			message({ body: 'I will!', own: true, senderName: 'You' }),
			samplePin
		],
		pinned: [samplePin],
		rsvps: sampleRsvps,
		myRsvp: sampleRsvps[1],
		unread: { count: 0, first: null },
		hasOlder: false,
		loadingOlder: false,
		canEdit: true,
		canDelete: true,
		picture: null,
		canChangePicture: true,
		canPin: true,
		canRemoveParticipants: true,
		organizers: ['@anna:localhost'],
		canDeleteOwnMessages: true,
		canDeleteOthersMessages: true,
		myName: 'You',
		myUserId: '@you:localhost',
		inviteLink: 'https://hyggr.example/invitation?token=6f2c9a',
		// Anna, the organiser, has answered, so only Cleo (on the list) and Dan
		// (joined with his own account) show as not answered yet.
		organizer: { name: 'Anna', userId: '@anna:localhost' },
		guests: [
			{ name: 'Anna', userId: '@anna:localhost' },
			{ name: 'Cleo', userId: '@cleo-1a2b:localhost' }
		],
		members: [
			{ name: 'Anna', userId: '@anna:localhost' },
			{ name: 'You', userId: '@you:localhost' },
			{ name: 'Dan', userId: '@dan:localhost' }
		]
	};

	// A plugin's message: a wheel that has picked Pizza.
	const sampleWheel = message({
		body: 'Where do we eat? Pizza',
		custom: {
			msgtype: 'hyggr.wheel',
			content: {
				question: 'Where do we eat?',
				options: ['Pizza', 'Sushi', 'Tacos'],
				spin: { index: 0, jitter: 10, turns: 5 }
			},
			related: []
		}
	});

	const EVENTS = [
		{
			roomId: '!a',
			title: 'Movie night',
			date: '2026-12-04T19:00',
			location: null,
			picture: null,
			icon: 'movie'
		},
		{ roomId: '!b', title: 'Julefrokost', date: null, location: null, picture: null, icon: null }
	];
</script>

{#snippet themes(content: Snippet<[string]>)}
	<!-- The same content in both themes: light-dark() follows color-scheme per element. -->
	<div class="grid gap-3 lg:grid-cols-2">
		{#each ['light', 'dark'] as scheme (scheme)}
			<div
				style="color-scheme: {scheme}"
				class="flex min-w-0 flex-col gap-3 rounded-md border border-default bg-canvas p-4 text-primary"
			>
				<span class="text-label-sm text-secondary uppercase">{scheme}</span>
				{@render content(scheme)}
			</div>
		{/each}
	</div>
{/snippet}

{#snippet component(name: string, note: string, content: Snippet<[string]>)}
	<section class="flex flex-col gap-2" id={name}>
		<h3 class="text-h3">
			{name} <span class="font-sans text-body-sm text-secondary">components/{name}.svelte</span>
		</h3>
		{#if note}<p class="text-body-sm text-secondary">{note}</p>{/if}
		{@render themes(content)}
	</section>
{/snippet}

<div class="mx-auto flex max-w-6xl flex-col gap-10 px-4 py-6">
	<header class="flex items-center gap-4">
		<h1 class="flex-1 text-h1">Hyggr design board</h1>
		<Button
			variant="icon"
			onClick={toggleTheme}
			ariaLabel={theme.current === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
		>
			{#if theme.current === 'dark'}<Sun class="h-6 w-6" />{:else}<Moon class="h-6 w-6" />{/if}
		</Button>
	</header>

	<nav class="flex flex-wrap gap-x-4 gap-y-1 text-label-sm text-accent-primary">
		<a href="#palette">Palette</a>
		<a href="#semantic">Semantic colors</a>
		<a href="#type">Type</a>
		<a href="#radius">Radius</a>
		<a href="#components">Components</a>
	</nav>

	<!-- Palette -->
	<section id="palette" class="flex flex-col gap-3">
		<h2 class="text-h2">Palette</h2>
		<p class="text-secondary">
			The raw colors in <code>app.css</code>. Prefer the semantic colors below in components, so
			dark mode works by itself.
		</p>
		<div class="flex flex-col gap-4">
			{#each hues as { hue, colors } (hue)}
				<div class="flex flex-wrap items-center gap-3">
					<span class="w-14 text-label">{hue}</span>
					{#each colors as c (c.name)}
						<div class="flex w-28 flex-col gap-1 text-caption">
							<div
								class="h-14 rounded-md border border-default"
								style="background: var(--color-{c.name})"
							></div>
							<span class="font-bold">{c.name}</span>
							<span class="text-secondary">{c.value}</span>
						</div>
					{/each}
				</div>
			{/each}
		</div>
	</section>

	<!-- Semantic colors -->
	<section id="semantic" class="flex flex-col gap-3">
		<h2 class="text-h2">Semantic colors</h2>
		<p class="text-secondary">
			Use these with any color utility: <code>bg-surface</code>, <code>text-secondary</code>,
			<code>border-default</code>, <code>outline-accent-primary</code>, …
		</p>
		{#each groups as { group, colors } (group)}
			<h3 class="text-h3">{group}</h3>
			<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
				{#each colors as c (c.name)}
					<div class="flex overflow-hidden rounded-md border border-default bg-surface">
						{#each [{ scheme: 'light', name: c.light }, { scheme: 'dark', name: c.dark }] as side (side.scheme)}
							<div
								class="h-20 w-14 shrink-0"
								style="background: var(--color-{side.name})"
								title="{side.scheme}: {side.name}"
							></div>
						{/each}
						<div class="flex min-w-0 flex-col justify-center gap-0.5 px-3 text-caption">
							<span class="text-label-sm">{c.name}</span>
							<span class="text-secondary">light: {c.light} {hex(c.light)}</span>
							<span class="text-secondary">dark: {c.dark} {hex(c.dark)}</span>
						</div>
					</div>
				{/each}
			</div>
		{/each}
	</section>

	<!-- Type -->
	<section id="type" class="flex flex-col gap-3">
		<h2 class="text-h2">Type</h2>
		<p class="text-secondary">The text styles in app.css, with their comments.</p>
		{#each textGroups as group (group)}
			<div class="flex flex-col gap-3 rounded-md border border-default bg-surface p-4">
				<h3 class="font-sans text-label-sm text-secondary">{group}</h3>
				{#each textStyles.filter((t) => t.group === group) as t (t.name)}
					<div class="flex flex-col gap-0.5 sm:flex-row sm:items-baseline sm:gap-4">
						<code class="w-28 shrink-0 text-caption text-secondary">text-{t.name}</code>
						<span class="min-w-0 flex-1 truncate" style={textStyle(t.name, t.heading)}
							>Who's bringing the snacks?</span
						>
						<span class="text-caption text-secondary sm:w-64 sm:shrink-0">{t.note}</span>
					</div>
				{/each}
			</div>
		{/each}
	</section>

	<!-- Radius -->
	<section id="radius" class="flex flex-col gap-3">
		<h2 class="text-h2">Radius</h2>
		<div class="flex flex-wrap gap-4">
			{#each [...radii, { name: 'full', value: '9999px', note: 'pills and circles, e.g. avatars' }] as r (r.name)}
				<div class="flex w-44 flex-col gap-2">
					<div
						class="h-20 border-2 border-accent-primary bg-surface"
						style="border-radius: {r.name === 'full' ? '9999px' : `var(--radius-${r.name})`}"
					></div>
					<code class="text-label-sm">rounded-{r.name}</code>
					<span class="text-caption text-secondary">{r.value}: {r.note}</span>
				</div>
			{/each}
		</div>
	</section>

	<!-- Components -->
	<section id="components" class="flex flex-col gap-8">
		<h2 class="text-h2">Components</h2>
		{#if missing.length}
			<p class="rounded-md bg-accent-glow/15 px-3 py-2 text-body-sm">
				Not on the board:
				{#each missing as name, i (name)}
					<code>{name}</code>{NOT_SHOWN[name] ? ` (${NOT_SHOWN[name]})` : ''}{i < missing.length - 1
						? ', '
						: ''}
				{/each}
			</p>
		{/if}

		{#snippet buttons()}
			<div class="flex flex-wrap items-center gap-3">
				<Button name="Primary" />
				<Button name="Secondary" variant="secondary" />
				<Button name="Danger" variant="danger" />
				<Button name="Disabled" disabled />
				<Button name="Link" variant="link" />
				<Button name="Muted link" variant="mutedLink" />
				<Button name="Danger link" variant="dangerLink" />
				<Button name="Small" size="small" />
				<Button name="Large" size="large" />
				<Button name="With icon" icon={CirclePlus} />
				<Button variant="icon" ariaLabel="Back"><ChevronLeft class="h-6 w-6" /></Button>
				<Button variant="pill" ariaLabel="Account"><Avatar mxc="" name="Anna" /></Button>
			</div>
		{/snippet}
		{@render component(
			'button',
			'Variants: primary, secondary, danger, link, mutedLink, dangerLink, icon, pill. Sizes small and large (primary, secondary, danger). An optional icon after the name.',
			buttons
		)}

		{#snippet inputs()}
			<InputField label="What's happening?" bind:value={inputValue} />
			<InputField label="Your name" bold placeholder="Alfred" hint="Shown to the others." />
			<InputField label="Description" multiline rows={2} placeholder="What should people know?" />
			<InputField label="Disabled" value="Can't change this" disabled />
			<InputField label="Borderless" value="https://hyggr.example/invitation" borderless readonly />
		{/snippet}
		{@render component('inputField', '', inputs)}

		{#snippet dateTimes()}
			<DateTimeField />
			<DateTimeField date="2026-12-24" time="18:30" />
			<DateTimeField date="2026-12-24" time="18:30" disabled />
		{/snippet}
		{@render component('dateTimeField', '', dateTimes)}

		{#snippet selects()}
			{@const sizes = [
				{ value: 'small', label: 'Small' },
				{ value: 'large', label: 'Large' }
			]}
			<SelectField label="Size" options={sizes} value="small" />
			<SelectField label="With a hint" options={sizes} hint="Shown under the dropdown." />
			<SelectField label="Disabled" options={sizes} disabled />
		{/snippet}
		{@render component('selectField', '', selects)}

		{#snippet checkboxes()}
			<Checkbox label="Encrypted event" bind:checked />
			<Checkbox label="Unchecked" />
			<Checkbox
				label="With a hint"
				hint="If enabled, only people in the event can read the chat. This can't be turned off later."
			/>
			<Checkbox label="Disabled" checked disabled />
		{/snippet}
		{@render component('checkbox', '', checkboxes)}
		{#snippet verifyDevices()}
			<!-- "needed": with another device, with both, with only a recovery key. -->
			<VerifyDevice step="needed" onStart={() => {}} />
			<VerifyDevice step="needed" onStart={() => {}} onRecover={() => {}} />
			<VerifyDevice step="needed" onRecover={() => {}} />
			<VerifyDevice step="incoming" />
			<VerifyDevice step="waiting" />
			<VerifyDevice
				step="emoji"
				emoji={[
					['🐶', 'Dog'],
					['🔑', 'Key'],
					['🌲', 'Tree'],
					['🎸', 'Guitar'],
					// The same emoji can come up twice.
					['🔑', 'Key'],
					['☂️', 'Umbrella'],
					['🍕', 'Pizza']
				]}
			/>
			<VerifyDevice step="done" />
			<VerifyDevice step="cancelled" />
		{/snippet}
		{@render component('verifyDevice', '', verifyDevices)}
		{#snippet recoveryKeys()}
			<RecoveryKey step="offer" />
			<RecoveryKey step="replace" />
			<RecoveryKey
				step="show"
				recoveryKey="EsTc 8Ywn gYNg 6Xvf WPDj 1Pxz dmFu 8Xbn 2YwB z1xD QHLz 3zLq"
			/>
			<RecoveryKey
				step="show"
				recoveryKey="EsTc 8Ywn gYNg 6Xvf WPDj 1Pxz dmFu 8Xbn 2YwB z1xD QHLz 3zLq"
				error="Could not save the recovery key. Try again."
			/>
			<RecoveryKey step="saved" />
			<RecoveryKey step="enter" />
			<RecoveryKey step="enter" error="That recovery key isn't right." />
			<RecoveryKey step="restoring" />
			<RecoveryKey step="restored" />
		{/snippet}
		{@render component('recoveryKey', '', recoveryKeys)}
		{#snippet search()}
			<SearchField
				showSearchIcon
				label="Search events"
				placeholder="Search events"
				maxlength={40}
			/>
		{/snippet}
		{@render component('searchField', '', search)}

		{#snippet textFields()}
			<div class="flex gap-3">
				<TextField text="Plain" /><TextField text="3" border />
				<TextField text="Sat 6 Dec, 19:00" icon={Clock} />
			</div>
		{/snippet}
		{@render component('textField', '', textFields)}

		{#snippet titles()}
			<Title title="ExtraLarge" size="ExtraLarge" />
			<Title title="Large" />
			<Title title="Medium" size="Medium" />
		{/snippet}
		{@render component('title', '', titles)}

		{#snippet badges()}
			<div class="flex flex-wrap gap-3">
				{#each STATUSES as status (status)}<RSVPBadge {status} />{/each}
			</div>
		{/snippet}
		{@render component('RSVPBadge', '', badges)}

		{#snippet names()}
			<div class="flex flex-col gap-2 text-secondary">
				<ParticipantName name="Olivia" organiser />
				<ParticipantName name="Olivia" organiser you />
				<ParticipantName name="Gus" you />
				<ParticipantName name="Anna" />
			</div>
		{/snippet}
		{@render component(
			'participantName',
			'The organiser, the organiser as you, you, and someone else.',
			names
		)}

		{#snippet picker()}
			<RsvpPicker
				selected={rsvp}
				onChoose={(a) => (rsvp = a)}
				counts={{ going: 4, maybe: 2, 'cant-go': 1 }}
			/>
			<RsvpPicker selected={null} onChoose={() => {}} disabled />
		{/snippet}
		{@render component(
			'rsvpPicker',
			'Interactive, with counts. The second one is disabled, without counts.',
			picker
		)}

		{#snippet avatars()}
			<div class="flex items-center gap-3">
				<Avatar mxc="" name="Anna" />
				<Avatar mxc="" name="Bo" size="large" />
			</div>
		{/snippet}
		{@render component('avatar', 'Without a picture: the first letter of the name.', avatars)}

		{#snippet cards()}
			<EventCard
				title="Movie night"
				date="Fri, 4 December at 19:00"
				location="A.C. Meyers Vænge 15"
				rsvp="going"
			/>
			<EventCard title="Rush hour" date="Date not decided yet" rsvp="maybe" />
			<EventCard title="No answer yet" date="Sat, 5 December at 12:00" />
		{/snippet}
		{@render component('eventCard', '', cards)}

		{#snippet list()}
			<EventList title="Upcoming" events={EVENTS} />
		{/snippet}
		{@render component('eventList', '', list)}

		{#snippet errors()}
			<ErrorMessage message="Couldn't reach the server. Check your connection." />
		{/snippet}
		{@render component('errorMessage', '', errors)}

		{#snippet chat()}
			<ol class="flex flex-col gap-2 rounded-md border border-default bg-surface px-6 py-4">
				{#each messages as m, i (m.id)}
					<ChatMessage
						message={m}
						showSender={i === 0}
						highlighted={i === 1}
						onRetry={() => {}}
						onTogglePin={() => togglePin(m.id)}
						onDelete={() => (messages = messages.filter((x) => x.id !== m.id))}
						onEndPoll={() => endPoll(m.id)}
					/>
				{/each}
				{#snippet wheelMessage()}
					<SpinWheel options={['Movie', 'Board games']} />
				{/snippet}
				<ChatMessage
					message={message({ body: '🎡 Spin the wheel: Movie, Board games' })}
					content={wheelMessage}
				/>
			</ol>
		{/snippet}
		{@render component(
			'chatMessage',
			'Others, own, sending, failed, pinned, outlined (after jumping to it), polls (yours can be ended), and a plugin message (a wheel) shown through `content`. Right click or long press a text message for the menu.',
			chat
		)}

		{#snippet chatPolls()}
			<ChatPoll poll={samplePoll} />
			<ChatPoll
				poll={{ ...samplePoll, mine: [], canEnd: true, canAddAnswer: true }}
				onEndPoll={() => {}}
				onAddAnswer={async () => {}}
			/>
			<ChatPoll poll={{ ...samplePoll, ended: true }} />
		{/snippet}
		{@render component(
			'chatPoll',
			'A poll from the chat, as in the chat and in the pinned messages: voted (multiple choice), yours (can be ended and get another answer), and ended.',
			chatPolls
		)}

		{#snippet tabRows()}
			<Tabs
				id="board-tabs-{crypto.randomUUID()}"
				label="Sample"
				bind:selected={selectedTab}
				tabs={[
					{ id: 'chat', label: 'Chat' },
					{ id: 'pinned', label: 'Pinned (3)', dot: 'new pins' }
				]}
			/>
			<Tabs
				id="board-tabs-{crypto.randomUUID()}"
				label="Sample"
				selected="pinned"
				tabs={[
					{ id: 'chat', label: 'Chat', dot: 'new messages' },
					{ id: 'pinned', label: 'Pinned (3)' }
				]}
			/>
			<Tabs
				id="board-tabs-{crypto.randomUUID()}"
				label="Sample"
				look="dots"
				bind:selected={selectedTab}
				tabs={[
					{ id: 'chat', label: 'Chat' },
					{ id: 'pinned', label: 'Pinned (3)', dot: 'new pins' }
				]}
			/>
		{/snippet}
		{@render component(
			'tabs',
			'A switch between tabs. Segmented (e.g. availability) or dots (the event page: one dot per page, the current one wider, something new in the glow colour). Arrow keys move between tabs.',
			tabRows
		)}

		{#snippet pinned()}
			{#snippet pinnedPoll(m: Message)}
				{#if m.poll}<ChatPoll poll={m.poll} />{/if}
			{/snippet}
			<div class="rounded-md border border-default bg-surface p-4">
				<PinnedList
					pinned={pins}
					onJump={() => {}}
					onUnpin={(id) => (pins = pins.filter((p) => p.id !== id))}
					widget={pinnedPoll}
				/>
			</div>
			<div class="flex flex-col rounded-md border border-default bg-surface">
				<PinnedList pinned={[]} onJump={() => {}} />
			</div>
		{/snippet}
		{@render component(
			'pinnedList',
			"The pinned messages: a poll (working as in the chat), text pins and one this device can't decrypt, with Unpin as an organiser; and empty, as a guest.",
			pinned
		)}

		{#snippet editEvents(scheme: string)}
			<div class="flex flex-wrap gap-3">
				{#each ['filled', 'empty', 'fails to save'] as state (state)}
					<Button variant="secondary" name={state} onClick={() => (editing = scheme + state)} />
					{#if editing === scheme + state}
						<EditEvent
							details={state === 'empty'
								? { title: '', description: '', date: null, location: null }
								: EDIT_DETAILS}
							onSave={async () => {
								await new Promise((r) => setTimeout(r, 1000));
								if (state === 'fails to save') throw new UserError("Couldn't save the changes.");
							}}
							onClose={() => (editing = null)}
							onDelete={state === 'empty'
								? undefined
								: async () => {
										await new Promise((r) => setTimeout(r, 1000));
										if (state === 'fails to save')
											throw new UserError("Couldn't delete the event.");
									}}
							canChangePicture={state === 'filled'}
						/>
					{/if}
				{/each}
			</div>
		{/snippet}
		{@render component(
			'editEvent',
			'A pop-up: tap to open it. "filled" can upload a picture instead of an icon. "empty" has no delete button, as for organisers who didn\'t create the event.',
			editEvents
		)}

		{#snippet polls()}
			<Poll question="Which day?" options={['Friday', 'Saturday', 'Sunday']} votes={[3, 1, 0]} />
			<Poll
				question="Which snacks?"
				options={['Chips', 'Popcorn', 'Fruit']}
				votes={[3, 2, 1]}
				voters={4}
				selected={[0, 1]}
				max={2}
			/>
			<Poll
				question="Pizza or sushi?"
				options={['Pizza', 'Sushi']}
				votes={[1, 3]}
				selected={[1]}
				ended
			>
				<span>4 votes · Final result</span>
			</Poll>
		{/snippet}
		{@render component(
			'poll',
			'Interactive: tap to vote. Multiple: tap several options (here at most 2); percentages are of the voters. Ended, with a footer.',
			polls
		)}

		{#snippet summaries()}
			<EventSummary
				roomId="!sample"
				room={sampleRoom}
				details={sampleDetails}
				reportErrors={ignoreErrors}
			/>
			<EventSummary
				roomId="!sample"
				room={{ ...sampleRoom, membership: 'invite', myRsvp: null }}
				details={sampleDetails}
				reportErrors={ignoreErrors}
			/>
		{/snippet}
		{@render component(
			'eventSummary',
			'The event page beside the chat, joined and invited.',
			summaries
		)}

		{#snippet pictures()}
			<EventPicture roomId="!sample" mxc={null} canChange reportErrors={ignoreErrors} />
			<EventPicture roomId="!sample" mxc={null} canChange={false} reportErrors={ignoreErrors} />
			<div class="flex gap-3">
				<EventPicture mxc={null} canChange={false} size="square" reportErrors={ignoreErrors} />
				<EventPicture mxc={null} canChange={false} size="small" reportErrors={ignoreErrors} />
				<EventPicture
					mxc={null}
					icon="birthday"
					canChange={false}
					size="square"
					reportErrors={ignoreErrors}
				/>
				<EventPicture
					mxc={null}
					icon="birthday"
					canChange={false}
					size="small"
					reportErrors={ignoreErrors}
				/>
			</div>
		{/snippet}
		{@render component(
			'eventPicture',
			'No picture yet, so the icon shows: a banner as an organiser and as a guest, then square and small with the default icon and with another one. A real picture needs a signed-in client.',
			pictures
		)}

		{#snippet rsvpLists()}
			<EventRsvps roomId="!sample" room={sampleRoom} reportErrors={ignoreErrors} />
			<EventRsvps
				roomId="!sample"
				room={{
					...sampleRoom,
					canEdit: false,
					canRemoveParticipants: false,
					details: { ...sampleDetails, maxParticipants: 6 }
				}}
				reportErrors={ignoreErrors}
			/>
			<EventRsvps
				roomId="!sample"
				room={{
					...sampleRoom,
					rsvps: [],
					myRsvp: null,
					guests: [],
					organizer: null,
					members: []
				}}
				reportErrors={ignoreErrors}
			/>
		{/snippet}
		{@render component(
			'eventRsvps',
			"Who's coming by answer (one is from before the plan changed) and who hasn't answered: as an organiser, who can remove participants, and as a guest in an event with a limit of 6. Then nobody yet.",
			rsvpLists
		)}

		{#snippet integerFields()}
			<IntegerField
				label="Participant limit"
				placeholder="No limit"
				hint="Everyone counts, also those who can't go"
			/>
			<IntegerField label="Participant limit (set)" value="8" />
			<IntegerField label="Participant limit (disabled)" value="8" disabled />
		{/snippet}
		{@render component(
			'integerField',
			'Interactive: type digits only, or step with − and +; − from 1 empties it. Then with a number, and disabled.',
			integerFields
		)}

		{#snippet iconPickers()}
			<IconPicker
				picture={samplePicture}
				onPicture={(file) => (samplePicture = URL.createObjectURL(file))}
				onRemovePicture={() => (samplePicture = null)}
			/>
			<IconPicker picture={rushHour} onPicture={() => {}} label="Picture (one chosen)" />
			<IconPicker value="dinner" label="Icon (without uploading)" />
			<IconPicker disabled onPicture={() => {}} label="Picture (disabled)" />
		{/snippet}
		{@render component(
			'iconPicker',
			'Interactive: upload a picture or tap an icon, one or the other; the default icon first. Then with a picture, icons only (for those who may not change the picture), and disabled.',
			iconPickers
		)}

		{#snippet invites()}
			<InviteLink link={sampleRoom.inviteLink ?? ''} reportErrors={ignoreErrors} />
		{/snippet}
		{@render component('inviteLink', 'Tapping the link or Copy puts it on the clipboard.', invites)}

		{#snippet chats()}
			<div class="flex h-96 flex-col">
				<EventChat
					roomId="!sample"
					room={sampleRoom}
					reportErrors={ignoreErrors}
					seen={new SeenPins('!sample')}
				/>
			</div>
		{/snippet}
		{@render component(
			'eventChat',
			'The messages and the composer. Sending needs a signed-in client.',
			chats
		)}

		{#snippet eventPins()}
			<div class="flex flex-col rounded-md border border-default bg-surface p-4">
				<EventPinned
					roomId="!sample"
					room={sampleRoom}
					reportErrors={ignoreErrors}
					seen={new SeenPins('!sample')}
					onJump={() => {}}
				/>
			</div>
			<div class="flex flex-col rounded-md border border-default bg-surface">
				<EventPinned
					roomId="!sample"
					room={{ ...sampleRoom, pinned: [], canPin: false }}
					reportErrors={ignoreErrors}
					seen={new SeenPins('!sample')}
					onJump={() => {}}
				/>
			</div>
		{/snippet}
		{@render component(
			'eventPinned',
			"An event's pinned messages, as an organiser (with Unpin); and none yet, as a guest.",
			eventPins
		)}

		{#snippet pluginMessages()}
			<PluginMessage
				roomId="!sample"
				room={sampleRoom}
				message={sampleWheel}
				openedAt={null}
				reportErrors={ignoreErrors}
			/>
		{/snippet}
		{@render component(
			'pluginMessage',
			"A plugin's message, here a wheel, as in the chat or pinned.",
			pluginMessages
		)}

		{#snippet composers()}
			<div class="pt-16">
				<MessageComposer roomId="!sample" reportErrors={ignoreErrors} />
			</div>
		{/snippet}
		{@render component(
			'messageComposer',
			'The bar below the chat: the + menu, the message box and Send.',
			composers
		)}

		{#snippet actionsMenu()}
			<!-- Room above for the menu, which opens upwards. -->
			<div class="flex h-24 items-end">
				<ChatActions
					actions={[{ label: 'Poll', icon: AlignLeft, onSelect: () => createPoll?.open() }]}
				/>
			</div>
		{/snippet}
		{@render component(
			'chatActions',
			'The + next to the message box. Its menu lists what can be added; Poll opens the poll sheet.',
			actionsMenu
		)}

		{#snippet pollSheet()}
			<Button name="Create a poll" onClick={() => createPoll?.open()} class="self-start" />
			<CreatePoll bind:this={createPoll} onCreate={async () => {}} />
		{/snippet}
		{@render component(
			'createPoll',
			'The sheet behind the + in the chat. Only one copy opens, from either theme.',
			pollSheet
		)}

		{#snippet sheets()}
			<div class="flex flex-wrap gap-3">
				<Button name="Open a sheet" onClick={() => sampleSheet?.open()} />
				<Button variant="secondary" name="Open a busy sheet" onClick={() => busySheet?.open()} />
			</div>
			<Sheet bind:this={sampleSheet} title="Mark when you're free" subtitle="Game night">
				<p class="p-4 text-body">The content scrolls when it doesn't fit; the footer stays.</p>
				{#snippet footer()}
					<Button variant="secondary" name="Cancel" onClick={() => sampleSheet?.close()} />
					<Button name="Save" onClick={() => sampleSheet?.close()} />
				{/snippet}
			</Sheet>
			<Sheet bind:this={busySheet} title="Saving" busy>
				<p class="p-4 text-body">
					While busy, Escape, the backdrop and the close button don't close it.
				</p>
				{#snippet footer()}
					<Button name="Done" onClick={() => busySheet?.close()} />
				{/snippet}
			</Sheet>
		{/snippet}
		{@render component(
			'sheet',
			'A modal sheet from the bottom, with an optional subtitle and a footer that stays put. Only one copy opens, from either theme.',
			sheets
		)}

		{#snippet wheel()}
			<SpinWheel options={['Pizza', 'Sushi', 'Tacos', 'Burgers']} />
			<SpinWheel
				title="Where do we eat?"
				subtitle=""
				options={['Pizza', 'Sushi', 'Tacos', 'Burgers']}
				spin={{ index: 2, jitter: 8, turns: 6 }}
			/>
			<SpinWheel
				title="Spins when it appears"
				subtitle=""
				options={['Movie', 'Board games']}
				spin={{ index: 0, jitter: -20, turns: 5 }}
				play
			/>
		{/snippet}
		{@render component(
			'spinWheel',
			'On its own (as on the home page), and with a fixed result as in the chat: shown at once, or spinning to it when it appears.',
			wheel
		)}
	</section>
</div>
