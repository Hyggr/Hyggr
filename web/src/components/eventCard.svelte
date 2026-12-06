<script lang="ts">
	import Clock from '@iconify-svelte/akar-icons/clock';
	import Location from '@iconify-svelte/akar-icons/location';
	import Title from './title.svelte';
	import RSVPBadge, { type RSVPStatus } from './RSVPBadge.svelte';
	import EventPicture from './eventPicture.svelte';

	let {
		title,
		mxc,
		icon,
		date,
		location,
		rsvp
	}: {
		title: string;
		mxc?: string;
		/** The event's icon, shown when it has no picture. */
		icon?: string | null;
		date: string;
		/** The place; without one, it says it's not decided yet. */
		location?: string | null;
		rsvp?: RSVPStatus;
	} = $props();
</script>

<div class="flex flex-row gap-4 rounded-md border border-default bg-surface p-4">
	<div class="relative shrink-0">
		<EventPicture
			mxc={mxc ?? null}
			{icon}
			canChange={false}
			size="small"
			reportErrors={async () => {}}
		/>
		{#if rsvp}
			<div class="absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-1/2">
				<RSVPBadge status={rsvp} />
			</div>
		{/if}
	</div>
	<div class="flex min-w-0 flex-col justify-around gap-1 wrap-break-word">
		<Title {title} size="Medium" />
		<p class="flex items-center gap-2">
			<Clock class="h-4 w-4 shrink-0 text-secondary" aria-hidden="true" />
			{date}
		</p>
		<p class="flex items-center gap-2">
			<Location class="h-4 w-4 shrink-0 text-secondary" aria-hidden="true" />
			{location || 'Place not decided yet'}
		</p>
	</div>
</div>
