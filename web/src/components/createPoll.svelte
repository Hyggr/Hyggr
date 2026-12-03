<script lang="ts">
	import { errorMessage } from '../lib/errors.ts';
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Button from './button.svelte';
	import ErrorMessage from './errorMessage.svelte';
	import Checkbox from './checkbox.svelte';
	import InputField from './inputField.svelte';

	let {
		onCreate
	}: {
		/** Sends the poll. The sheet closes when it resolves and shows the error if it throws. */
		onCreate: (question: string, answers: string[], multiple: boolean) => Promise<void>;
	} = $props();

	// The same limits as Element, so polls look the same there.
	const MAX_ANSWERS = 20;
	const MAX_LENGTH = 340;

	// A modal <dialog> styled as a sheet from the bottom, like the pinned messages.
	let sheet = $state<HTMLDialogElement>();
	let question = $state('');
	let answers = $state(['', '']);
	let multiple = $state(false);
	let error = $state('');
	let sending = $state(false);

	const filled = $derived(answers.map((a) => a.trim()).filter(Boolean));
	const ready = $derived(question.trim() !== '' && filled.length >= 2);

	/** Opens the sheet with an empty poll. */
	export function open() {
		question = '';
		answers = ['', ''];
		multiple = false;
		error = '';
		sheet?.showModal();
	}

	function close() {
		sheet?.close();
	}

	// Tapping the dimmed backdrop: the click lands on the <dialog> itself.
	function onSheetClick(e: MouseEvent) {
		if (e.target === sheet) close();
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!ready || sending) return;
		sending = true;
		error = '';
		try {
			await onCreate(question.trim(), filled, multiple);
			close();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			sending = false;
		}
	}
</script>

<dialog
	bind:this={sheet}
	onclick={onSheetClick}
	aria-labelledby="create-poll-title"
	class="mx-auto mt-auto above-keyboard w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col starting:open:translate-y-full"
>
	<header class="flex items-center gap-3 border-b border-default px-4 py-3">
		<h2 id="create-poll-title" class="flex-1 text-h3">Create a poll</h2>
		<button
			type="button"
			onclick={close}
			aria-label="Close"
			class="rounded-full p-1 text-secondary hover:bg-subtle"
		>
			<Cross class="h-5 w-5" aria-hidden="true" />
		</button>
	</header>
	<form
		onsubmit={submit}
		class="flex flex-col gap-4 overflow-y-auto px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]"
	>
		<InputField
			label="Question"
			bold
			id="poll-question"
			bind:value={question}
			placeholder="What should we do?"
			maxlength={MAX_LENGTH}
		/>
		<fieldset class="flex flex-col gap-2">
			<legend class="mb-2 text-label">Answers</legend>
			{#each answers as _, i (i)}
				<div class="flex items-center gap-2">
					<input
						bind:value={answers[i]}
						id="poll-answer-{i}"
						aria-label="Answer {i + 1}"
						placeholder="Answer {i + 1}"
						maxlength={MAX_LENGTH}
						class="min-w-0 flex-1 rounded-md border border-default bg-subtle px-3 py-2 text-body placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary"
					/>
					{#if answers.length > 2}
						<button
							type="button"
							onclick={() => (answers = answers.filter((_, j) => j !== i))}
							aria-label="Remove answer {i + 1}"
							class="shrink-0 rounded-full p-1 text-secondary hover:bg-subtle"
						>
							<Cross class="h-4 w-4" aria-hidden="true" />
						</button>
					{/if}
				</div>
			{/each}
			{#if answers.length < MAX_ANSWERS}
				<Button
					variant="link"
					name="Add an answer"
					onClick={() => (answers = [...answers, ''])}
					class="self-start"
				/>
			{/if}
		</fieldset>
		<Checkbox label="Allow more than one answer" bind:checked={multiple} />
		<ErrorMessage message={error} />
		<div class="flex justify-end gap-2">
			<Button variant="secondary" name="Cancel" onClick={close} />
			<Button type="submit" name="Create poll" disabled={!ready || sending} />
		</div>
	</form>
</dialog>
