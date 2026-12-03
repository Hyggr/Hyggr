<script lang="ts">
	import type { PollInfo } from '../lib/polls.ts';
	import Poll from './poll.svelte';

	/** A poll from the chat, with its vote count and End poll: in the chat and on the Pinned tab. */
	let {
		poll,
		onVote,
		onEndPoll
	}: {
		poll: PollInfo;
		/** Called with the IDs of your answers; none when you take your vote back. */
		onVote?: (answerIds: string[]) => void;
		/** Given to end it. Shown only for a poll you started (poll.canEnd). */
		onEndPoll?: () => void;
	} = $props();

	const multiple = $derived(poll.maxSelections > 1);
	// The chat hands over a new copy of the poll on every sync. Keyed as text,
	// `mine` only changes when your answers do, so a sync doesn't undo a pick
	// that is still on its way to the server.
	const mineKey = $derived(poll.mine.join());
	const mine = $derived(mineKey ? mineKey.split(',').map(Number) : []);
	// For one answer each, votes and people are the same; otherwise count people.
	const count = $derived(
		multiple
			? `${poll.voters} ${poll.voters === 1 ? 'person' : 'people'} voted · Pick any`
			: `${poll.voters} ${poll.voters === 1 ? 'vote' : 'votes'}`
	);
</script>

<Poll
	question={poll.question}
	options={poll.answers.map((a) => a.text)}
	votes={poll.votes}
	voters={poll.voters}
	selected={mine}
	{multiple}
	ended={poll.ended}
	onVote={(indexes) => onVote?.(indexes.map((i) => poll.answers[i].id))}
>
	<span>{count}{poll.ended ? ' · Final result' : ''}</span>
	{#if poll.canEnd && onEndPoll}
		<button type="button" onclick={onEndPoll} class="text-label-sm text-accent-primary">
			End poll
		</button>
	{/if}
</Poll>
