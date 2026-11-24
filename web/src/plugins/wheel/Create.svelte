<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import type { CreateProps } from '../types.ts';
	import { MAX_OPTIONS, MIN_OPTIONS, postWheel } from './wheel.ts';

	/** The sheet for posting a wheel: what it decides, and 2 to 10 options. */
	let { roomId, onSend }: CreateProps = $props();

	// A modal <dialog> styled as a sheet from the bottom, like the poll sheet.
	let sheet = $state<HTMLDialogElement>();
	let question = $state('');
	let options = $state(['', '']);
	let error = $state('');
	let sending = $state(false);

	const filled = $derived(options.map((o) => o.trim()).filter(Boolean));

	/** Opens the sheet with two empty options. */
	export function open() {
		question = '';
		options = ['', ''];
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
		if (filled.length < MIN_OPTIONS || sending) return;
		sending = true;
		error = '';
		try {
			onSend();
			await postWheel(roomId, question.trim(), filled);
			close();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			sending = false;
		}
	}
</script>

<dialog
	bind:this={sheet}
	onclick={onSheetClick}
	aria-labelledby="create-wheel-title"
	class="mx-auto mt-auto mb-0 max-h-[90dvh] w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col starting:open:translate-y-full"
>
	<header class="flex items-center gap-3 border-b border-default px-4 py-3">
		<h2 id="create-wheel-title" class="flex-1 text-h3">Spin the wheel</h2>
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
			label="What should it decide? (optional)"
			bold
			id="wheel-question"
			bind:value={question}
			placeholder="Where do we eat?"
			maxlength={140}
		/>
		<fieldset class="flex flex-col gap-2">
			<legend class="mb-2 text-label">Options</legend>
			{#each options as _, i (i)}
				<div class="flex items-center gap-2">
					<input
						bind:value={options[i]}
						id="wheel-option-{i}"
						aria-label="Option {i + 1}"
						placeholder="Option {i + 1}"
						maxlength={40}
						class="min-w-0 flex-1 rounded-md border border-default bg-subtle px-3 py-2 text-body placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary"
					/>
					{#if options.length > MIN_OPTIONS}
						<button
							type="button"
							onclick={() => (options = options.filter((_, j) => j !== i))}
							aria-label="Remove option {i + 1}"
							class="shrink-0 rounded-full p-1 text-secondary hover:bg-subtle"
						>
							<Cross class="h-4 w-4" aria-hidden="true" />
						</button>
					{/if}
				</div>
			{/each}
			{#if options.length < MAX_OPTIONS}
				<Button
					variant="link"
					name="Add an option"
					onClick={() => (options = [...options, ''])}
					class="self-start"
				/>
			{/if}
		</fieldset>
		<ErrorMessage message={error} />
		<div class="flex justify-end gap-2">
			<Button variant="secondary" name="Cancel" onClick={close} />
			<Button type="submit" name="Spin!" disabled={filled.length < MIN_OPTIONS || sending} />
		</div>
	</form>
</dialog>
