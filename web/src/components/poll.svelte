<script lang="ts">
	import type { Snippet } from 'svelte';
	import Title from './title.svelte';

	let {
		question,
		options,
		votes = $bindable(options.map(() => 0)),
		voters = $bindable(),
		selected = $bindable([]),
		multiple = false,
		max = Infinity,
		ended = false,
		onVote,
		children,
		after
	}: {
		question: string;
		/** Any number of choices. */
		options: string[];
		/** Vote count per option, same order as `options`. Bindable. */
		votes?: number[];
		/**
		 * How many people voted, which percentages are of. Defaults to the sum of
		 * the votes, which is the same when everyone picks one option. Bindable.
		 */
		voters?: number;
		/** Indexes of the options the current user voted for. Bindable. */
		selected?: number[];
		/** Whether the current user may pick more than one option. */
		multiple?: boolean;
		/** With `multiple`: how many options they may pick at most. */
		max?: number;
		/** Ended: shows the final result and takes no more votes. */
		ended?: boolean;
		/** Called after the user votes, changes their vote, or removes it (empty). */
		onVote?: (indexes: number[]) => void;
		/** Shown below the answers, e.g. the number of votes. */
		children?: Snippet;
		/** Shown at the bottom, under `children`, e.g. a field to add an answer. */
		after?: Snippet;
	} = $props();

	const total = $derived(voters ?? options.reduce((sum, _, i) => sum + (votes[i] ?? 0), 0));

	function percent(i: number) {
		return total === 0 ? 0 : Math.round(((votes[i] ?? 0) / total) * 100);
	}

	/**
	 * Click an option to vote, the same one to remove it. With one option
	 * allowed, clicking another moves your vote; otherwise it's added.
	 */
	function vote(i: number) {
		if (ended) return;
		const had = selected.includes(i);
		if (!had && multiple && selected.length >= max) return;
		const next = had
			? selected.filter((j) => j !== i)
			: multiple
				? [...selected, i].sort((a, b) => a - b)
				: [i];
		const counts = options.map((_, j) => votes[j] ?? 0);
		for (const j of selected) counts[j] = Math.max(0, counts[j] - 1);
		for (const j of next) counts[j] += 1;
		if (voters !== undefined) voters += (next.length ? 1 : 0) - (selected.length ? 1 : 0);
		votes = counts;
		selected = next;
		onVote?.(next);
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
					aria-pressed={selected.includes(i)}
					aria-label="{option}, {p}% ({votes[i] ?? 0} {(votes[i] ?? 0) === 1 ? 'vote' : 'votes'})"
					class={'relative grid w-full overflow-hidden rounded-md bg-subtle text-left text-body-sm ' +
						(selected.includes(i) ? 'ring-2 ring-secondary ring-offset-2 ring-offset-surface' : '')}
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
	{@render after?.()}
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
