<script lang="ts">
	import Crown from '@iconify-svelte/akar-icons/crown';

	/**
	 * A person's name, with badges after it for the organiser and for yourself.
	 * Badges rather than text after the name, so nobody can look like the
	 * organiser by putting "(organiser)" in their name.
	 */
	let {
		name,
		organiser = false,
		you = false
	}: { name: string; organiser?: boolean; you?: boolean } = $props();

	const badge =
		'inline-flex shrink-0 items-center gap-1 rounded-full bg-subtle px-2 text-label-sm text-primary';
</script>

<span class="inline-flex max-w-full flex-wrap items-center gap-x-1.5 gap-y-1">
	<span class="min-w-0 wrap-break-word">{name}</span>
	{#if organiser}
		<span class={badge}>
			<Crown class="h-3.5 w-3.5 text-organiser" aria-hidden="true" />Organiser
		</span>
	{/if}
	{#if you}
		<span class={badge}>You</span>
	{/if}
</span>
