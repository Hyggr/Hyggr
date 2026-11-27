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
		/** Called with the answer's ID, or null when you take your vote back. */
		onVote?: (answerId: string | null) => void;
		/** Given to end it. Shown only for a poll you started (poll.canEnd). */
		onEndPoll?: () => void;
	} = $props();

	const votes = $derived(poll.votes.reduce((sum, n) => sum + n, 0));
</script>

<Poll
	question={poll.question}
	options={poll.answers.map((a) => a.text)}
	votes={poll.votes}
	selected={poll.mine}
	ended={poll.ended}
	onVote={(i) => onVote?.(i === null ? null : poll.answers[i].id)}
>
	<span>
		{votes}
		{votes === 1 ? 'vote' : 'votes'}{poll.ended ? ' · Final result' : ''}
	</span>
	{#if poll.canEnd && onEndPoll}
		<button type="button" onclick={onEndPoll} class="text-label-sm text-accent-primary">
			End poll
		</button>
	{/if}
</Poll>
