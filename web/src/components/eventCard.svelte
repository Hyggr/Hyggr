<script lang="ts">
	import Title from './title.svelte';
	import RSVPBadge, { type RSVPStatus } from './RSVPBadge.svelte';

	let {
		title,
		alt,
		src,
		date,
		rsvp
	}: { title: string; alt?: string; src?: string; date: string; rsvp?: RSVPStatus } = $props();
</script>

<div class="flex flex-row gap-4 rounded-md border border-default bg-surface p-4">
	<div class="relative shrink-0">
		{#if src}
			<img
				{alt}
				{src}
				sizes="auto, (max-width: 30em) 100vw, (max-width: 50em) 50vw, calc(33vw - 100px)"
				width="100"
				height="100"
				class="rounded-md"
			/>
		{:else}
			<!-- No picture for the event yet -->
			<div class="h-[100px] w-[100px] rounded-md bg-subtle"></div>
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
