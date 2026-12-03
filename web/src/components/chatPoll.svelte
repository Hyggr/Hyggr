<script lang="ts">
	import { tick } from 'svelte';
	import { MAX_ANSWER_LENGTH, MAX_ANSWERS, type PollInfo } from '../lib/polls.ts';
	import Button from './button.svelte';
	import ErrorMessage from './errorMessage.svelte';
	import InputField from './inputField.svelte';
	import Poll from './poll.svelte';

	/**
	 * A poll from the chat, with its vote count, End poll and Add an answer:
	 * in the chat and on the Pinned tab.
	 */
	let {
		poll,
		onVote,
		onEndPoll,
		onAddAnswer
	}: {
		poll: PollInfo;
		/** Called with the IDs of your answers; none when you take your vote back. */
		onVote?: (answerIds: string[]) => void;
		/** Given to end it. Shown only for a poll you started (poll.canEnd). */
		onEndPoll?: () => void;
		/**
		 * Given to add an answer. Shown only for a poll you started (poll.canEnd).
		 * Errors are shown on the event page, and the promise then rejects.
		 */
		onAddAnswer?: (text: string) => Promise<void>;
	} = $props();

	const multiple = $derived(poll.maxSelections > 1);
	// The chat hands over a new copy of the poll on every sync. Keyed as text,
	// `mine` only changes when your answers do.
	const mineKey = $derived(poll.mine.join());
	const mine = $derived(mineKey ? mineKey.split(',').map(Number) : []);
	// Your newest picks, until the chat has them: the echo of an earlier vote
	// mustn't undo them, or the next tap would build on the older picks.
	let sent = $state<number[] | null>(null);
	$effect(() => {
		if (sent && sent.join() === mineKey) sent = null;
	});
	const selected = $derived(sent ?? mine);
	// For one answer each, votes and people are the same; otherwise count people.
	const count = $derived(
		multiple
			? `${poll.voters} ${poll.voters === 1 ? 'person' : 'people'} voted · ` +
					(poll.maxSelections < poll.answers.length
						? `Pick up to ${poll.maxSelections}`
						: 'Pick any')
			: `${poll.voters} ${poll.voters === 1 ? 'vote' : 'votes'}`
	);

	const canAdd = $derived(poll.canEnd && !!onAddAnswer && poll.answers.length < MAX_ANSWERS);
	let adding = $state(false);
	let text = $state('');
	let error = $state('');
	let sending = $state(false);
	let field = $state<HTMLElement>();

	async function startAdding() {
		adding = true;
		text = '';
		error = '';
		await tick();
		field?.querySelector('input')?.focus();
	}

	async function add(e: SubmitEvent) {
		e.preventDefault();
		const answer = text.trim();
		if (!answer || sending || !onAddAnswer) return;
		if (!canAdd) {
			adding = false;
			return;
		}
		if (poll.answers.some((a) => a.text.trim().toLowerCase() === answer.toLowerCase())) {
			error = 'That’s already an answer.';
			return;
		}
		sending = true;
		try {
			await onAddAnswer(answer);
			adding = false;
		} catch {
			// Shown on the event page.
		} finally {
			sending = false;
		}
	}
</script>

<Poll
	question={poll.question}
	options={poll.answers.map((a) => a.text)}
	votes={poll.votes}
	voters={poll.voters}
	{selected}
	{multiple}
	max={poll.maxSelections}
	ended={poll.ended}
	onVote={(indexes) => {
		sent = indexes;
		onVote?.(indexes.map((i) => poll.answers[i].id));
	}}
>
	<span>{count}{poll.ended ? ' · Final result' : ''}</span>
	<span class="flex items-center gap-3">
		{#if canAdd && !adding}
			<button type="button" onclick={startAdding} class="text-label-sm text-accent-primary">
				Add an answer
			</button>
		{/if}
		{#if poll.canEnd && onEndPoll}
			<button type="button" onclick={onEndPoll} class="text-label-sm text-accent-primary">
				End poll
			</button>
		{/if}
	</span>
	{#snippet after()}
		{#if adding}
			<form
				bind:this={field}
				onsubmit={add}
				class="flex flex-col gap-2 border-t border-default px-4 py-3"
			>
				<InputField
					label="New answer"
					bind:value={text}
					oninput={() => (error = '')}
					maxlength={MAX_ANSWER_LENGTH}
					disabled={sending}
				/>
				<ErrorMessage message={error} />
				<div class="flex justify-end gap-2">
					<Button
						variant="secondary"
						name="Cancel"
						onClick={() => (adding = false)}
						disabled={sending}
					/>
					<Button type="submit" name="Add" disabled={sending || !text.trim()} />
				</div>
			</form>
		{/if}
	{/snippet}
</Poll>
