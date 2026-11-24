<script lang="ts">
	import type { Snippet } from 'svelte';
	import Title from './title.svelte';

	let {
		question,
		options,
		votes = $bindable(options.map(() => 0)),
		selected = $bindable<number | null>(null),
		ended = false,
		onVote,
		children
	}: {
		question: string;
		/** Any number of choices. */
		options: string[];
		/** Vote count per option, same order as `options`. Bindable. */
		votes?: number[];
		/** Index of the option the current user voted for, or null. Bindable. */
		selected?: number | null;
		/** Ended: shows the final result and takes no more votes. */
		ended?: boolean;
		/** Called after the user votes, changes vote, or removes their vote (null). */
		onVote?: (index: number | null) => void;
		/** Shown below the answers, e.g. the number of votes. */
		children?: Snippet;
	} = $props();

	const total = $derived(options.reduce((sum, _, i) => sum + (votes[i] ?? 0), 0));

	function percent(i: number) {
		return total === 0 ? 0 : Math.round(((votes[i] ?? 0) / total) * 100);
	}

	/** Click an option to vote, another to move your vote, the same one to remove it. */
	function vote(i: number) {
		if (ended) return;
		const next = options.map((_, j) => votes[j] ?? 0);
		if (selected !== null) next[selected] = Math.max(0, next[selected] - 1);
		const newSelected = selected === i ? null : i;
		if (newSelected !== null) next[newSelected] += 1;
		votes = next;
		selected = newSelected;
		onVote?.(newSelected);
	}
</script>

<section class="overflow-hidden rounded-md border border-default bg-surface">
	<div class="bg-accent-primary px-4 py-3 text-center text-on-accent">
		<Title title={question} />
	</div>

	<ul class="flex flex-col gap-3 p-4">
		{#each options as option, i (i)}
			{@const p = percent(i)}
			<li>
				<button
					onclick={() => vote(i)}
					disabled={ended}
					aria-pressed={selected === i}
					aria-label="{option}, {p}% ({votes[i] ?? 0} {(votes[i] ?? 0) === 1 ? 'vote' : 'votes'})"
					class={'relative grid w-full overflow-hidden rounded-md bg-subtle text-left text-body-sm ' +
						(selected === i ? 'ring-2 ring-secondary ring-offset-2 ring-offset-surface' : '')}
				>
					<!-- Base layer: dark text on the light track -->
					<span
						class="col-start-1 row-start-1 flex items-center justify-between px-3 py-2 text-primary"
						aria-hidden="true"
					>
						<span class="truncate">{option}</span>
						<span class="ml-3 font-bold tabular-nums">{p}%</span>
					</span>
					<!-- Fill layer: same content in light text on the blue bar, clipped to the
					     percentage so text stays readable where the bar ends mid-word. -->
					<span
						class="fill col-start-1 row-start-1 flex items-center justify-between bg-accent-primary px-3 py-2 text-on-accent"
						style:clip-path="inset(0 {100 - p}% 0 0)"
						aria-hidden="true"
					>
						<span class="truncate">{option}</span>
						<span class="ml-3 font-bold tabular-nums">{p}%</span>
					</span>
				</button>
			</li>
		{/each}
	</ul>
	{#if children}
		<div class="flex items-center justify-between gap-2 px-4 pb-3 text-body-sm text-secondary">
			{@render children()}
		</div>
	{/if}
</section>

<style>
	.fill {
		transition: clip-path 400ms ease-out;
	}

	@media (prefers-reduced-motion: reduce) {
		.fill {
			transition: none;
		}
	}
</style>
