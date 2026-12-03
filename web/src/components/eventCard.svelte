<script lang="ts">
	import Title from './title.svelte';
	import RSVPBadge, { type RSVPStatus } from './RSVPBadge.svelte';
	import EventPicture from './eventPicture.svelte';

	let {
		title,
		mxc,
		icon,
		date,
		rsvp
	}: {
		title: string;
		mxc?: string;
		/** The event's predefined icon, shown when it has no picture. */
		icon?: string | null;
		date: string;
		rsvp?: RSVPStatus;
	} = $props();
</script>

<div class="flex flex-row gap-4 rounded-md border border-default bg-surface p-4">
	<div class="relative shrink-0">
		{#if mxc || icon}
			<EventPicture
				mxc={mxc ?? null}
				{icon}
				canChange={false}
				size="small"
				reportErrors={async () => {}}
			/>
		{:else}
			<!-- No picture for the event yet -->
			<div class="h-25 w-25 rounded-md bg-subtle"></div>
		{/if}
		{#if rsvp}
			<div class="absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-1/2">
				<RSVPBadge status={rsvp} />
			</div>
		{/if}
	</div>
	<div class="flex flex-col justify-around">
		<Title {title} size="Medium" />
		<p>{date}</p>
	</div>
</div>
