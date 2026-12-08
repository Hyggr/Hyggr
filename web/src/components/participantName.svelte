<script lang="ts">
	import Crown from '@iconify-svelte/akar-icons/crown';

	/**
	 * A person's name, with a crown before it for the organiser and a "You"
	 * badge after it for yourself. Drawn rather than written after the name, so
	 * nobody can look like the organiser by putting "(organiser)" in their name.
	 */
	let {
		name,
		organiser = false,
		you = false
	}: { name: string; organiser?: boolean; you?: boolean } = $props();
</script>

<span class="inline-flex max-w-full items-center gap-1.5">
	{#if organiser}
		<Crown class="h-4 w-4 shrink-0 text-organiser" role="img" aria-label="Organiser" />
	{/if}
	<span class="min-w-0 wrap-break-word">{name}</span>
	{#if you}
		<span class="shrink-0 rounded-full bg-subtle px-2 text-label-sm text-primary">You</span>
	{/if}
</span>
