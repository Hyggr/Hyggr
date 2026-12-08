<script lang="ts">
	import { ANSWERS, type Answer } from '../lib/eventRoom.svelte.ts';
	import { RSVP_LABELS } from './RSVPBadge.svelte';

	let {
		selected,
		onChoose,
		disabled = false,
		counts
	}: {
		/** Your current answer, or null if you haven't answered. */
		selected: Answer | null;
		/** Called with the tapped answer, or with null when you tap your answer to take it back. */
		onChoose: (answer: Answer | null) => void;
		disabled?: boolean;
		/** How many have given each answer, shown in its button, e.g. "Going (2)". */
		counts?: Record<Answer, number>;
	} = $props();

	// Outlined in the answer's colour; the chosen one is filled.
	const styles: Record<Answer, { idle: string; chosen: string }> = {
		going: { idle: 'border-going text-going', chosen: 'border-going bg-going text-on-accent' },
		maybe: { idle: 'border-maybe text-maybe', chosen: 'border-maybe bg-maybe text-on-accent' },
		'cant-go': {
			idle: 'border-cant-go text-cant-go',
			chosen: 'border-cant-go bg-cant-go text-on-accent'
		}
	};
</script>

<div class="flex flex-col gap-1">
	<div class="grid grid-cols-3 gap-2" role="group" aria-label="Your answer">
		{#each ANSWERS as a (a)}
			{@const chosen = selected === a}
			<button
				type="button"
				onclick={() => onChoose(chosen ? null : a)}
				{disabled}
				aria-pressed={chosen}
				class={'rounded-md border-2 px-1 py-2 text-label disabled:opacity-60 ' +
					(chosen ? styles[a].chosen : styles[a].idle)}
			>
				{RSVP_LABELS[a]}{#if counts}&nbsp;({counts[a]}){/if}
			</button>
		{/each}
	</div>
	{#if selected}
		<span class="text-caption text-secondary">Tap your answer again to take it back.</span>
	{/if}
</div>
