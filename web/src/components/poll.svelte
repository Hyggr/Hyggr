<script lang="ts">
	import Title from "./title.svelte";

	let {
		question,
		options,
		votes = $bindable(options.map(() => 0)),
		selected = $bindable<number | null>(null),
		onVote
	}: {
		question: string;
		/** Any number of choices. */
		options: string[];
		/** Vote count per option, same order as `options`. Bindable. */
		votes?: number[];
		/** Index of the option the current user voted for, or null. Bindable. */
		selected?: number | null;
		/** Called after the user votes, changes vote, or removes their vote (null). */
		onVote?: (index: number | null) => void;
	} = $props();

	const total = $derived(options.reduce((sum, _, i) => sum + (votes[i] ?? 0), 0));

	function percent(i: number) {
		return total === 0 ? 0 : Math.round(((votes[i] ?? 0) / total) * 100);
	}

	/** Click an option to vote, another to move your vote, the same one to remove it. */
	function vote(i: number) {
		const next = options.map((_, j) => votes[j] ?? 0);
		if (selected !== null) next[selected] = Math.max(0, next[selected] - 1);
		const newSelected = selected === i ? null : i;
		if (newSelected !== null) next[newSelected] += 1;
		votes = next;
		selected = newSelected;
		onVote?.(newSelected);
	}
</script>

<section class="overflow-hidden rounded-2xl border border-default bg-surface">
	<div class="text-center px-4 py-3 bg-accent-primary">
        <Title title={question}/>
    </div>

	<ul class="flex flex-col gap-3 p-4">
		{#each options as option, i (i)}
			{@const p = percent(i)}
			<li>
				<button
					onclick={() => vote(i)}
					aria-pressed={selected === i}
					aria-label="{option}, {p}% ({votes[i] ?? 0} votes)"
					class={'relative grid w-full overflow-hidden rounded-lg bg-subtle text-left text-sm ' +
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
