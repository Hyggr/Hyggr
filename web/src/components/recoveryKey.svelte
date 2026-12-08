<script lang="ts">
	import Check from '@iconify-svelte/akar-icons/check';
	import Copy from '@iconify-svelte/akar-icons/copy';
	import Button from './button.svelte';
	import ErrorMessage from './errorMessage.svelte';
	import InputField from './inputField.svelte';

	type Step =
		'offer' | 'replace' | 'show' | 'saving' | 'saved' | 'enter' | 'restoring' | 'restored';

	let {
		step,
		recoveryKey = '',
		error = '',
		onCreate,
		onSaved,
		onRestore,
		onClose
	}: {
		/**
		 * "offer", "show", "saving", "saved": making a recovery key on a device
		 * that has the account's keys. "replace": one is saved, and this device
		 * can make a new one. "enter", "restoring", "restored": using it on a new
		 * device.
		 */
		step: Step;
		/** The new key, while step is "show". */
		recoveryKey?: string;
		/** What went wrong, shown under "show" and "enter". */
		error?: string;
		/** "Create recovery key" on "offer", "Make a new recovery key" on "replace". */
		onCreate?: () => void;
		/** "I've saved it" on "show". */
		onSaved?: () => void;
		/** "Restore" on "enter", with what was typed. */
		onRestore?: (key: string) => void;
		/** "Cancel" and "Close". */
		onClose?: () => void;
	} = $props();

	let typed = $state('');

	let copied = $state(false);
	let copiedTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => clearTimeout(copiedTimer));

	async function copy() {
		try {
			await navigator.clipboard.writeText(recoveryKey);
			copied = true;
			clearTimeout(copiedTimer);
			copiedTimer = setTimeout(() => (copied = false), 2000);
		} catch {
			// No clipboard (e.g. not allowed): the key can still be selected by hand.
		}
	}
</script>

<section
	aria-live="polite"
	class="flex flex-col gap-3 rounded-md border border-default bg-surface p-4 text-primary"
>
	{#if step === 'offer'}
		<h2 class="text-h3">Save a recovery key</h2>
		<p class="text-body-sm text-secondary">
			If you lose this device and have no other, a recovery key is the only way to read your
			encrypted messages on a new one.
		</p>
		<Button name="Create recovery key" class="self-start" onClick={onCreate} />
	{:else if step === 'replace'}
		<h2 class="text-h3">Recovery key</h2>
		<p class="text-body-sm text-secondary">
			A recovery key is saved. On a new device without another one to approve it, choose "Use
			recovery key" there.
		</p>
		<p class="text-body-sm text-secondary">
			Lost it, or someone else might have it? Make a new one. Once you've saved it, the old one
			stops working.
		</p>
		<Button
			name="Make a new recovery key"
			variant="secondary"
			class="self-start"
			onClick={onCreate}
		/>
	{:else if step === 'show' || step === 'saving'}
		<h2 class="text-h3">Your recovery key</h2>
		<p class="text-body-sm text-secondary">
			Write it down or keep it in a password manager. It's shown only this once, and nobody can give
			it to you again.
		</p>
		<!-- The key is in groups of four, so it breaks between groups on a phone. -->
		<p class="rounded-md bg-subtle px-3 py-2 text-body-lg break-words select-all">
			{recoveryKey}
		</p>
		<Button variant="link" onClick={copy} class="self-start">
			{#if copied}
				<Check class="-mr-1 -ml-0.5 h-4 w-4" /> Copied
			{:else}
				<Copy class="-mr-1 -ml-0.5 h-4 w-4" /> Copy recovery key
			{/if}
		</Button>
		<ErrorMessage message={error} />
		<div class="flex gap-2">
			<Button name="I've saved it" onClick={onSaved} disabled={step === 'saving'} />
			<Button name="Cancel" variant="secondary" onClick={onClose} disabled={step === 'saving'} />
		</div>
	{:else if step === 'saved'}
		<h2 class="text-h3">Recovery key saved</h2>
		<p class="text-body-sm text-secondary">
			On a new device, choose "Use recovery key" to read your earlier messages.
		</p>
		<Button name="Close" variant="secondary" class="self-start" onClick={onClose} />
	{:else if step === 'enter' || step === 'restoring'}
		<h2 class="text-h3">Use your recovery key</h2>
		<form
			class="flex flex-col gap-3"
			onsubmit={(e) => {
				e.preventDefault();
				onRestore?.(typed);
			}}
		>
			<InputField
				label="Recovery key"
				bind:value={typed}
				autocomplete="off"
				autocapitalize="off"
				spellcheck="false"
				disabled={step === 'restoring'}
			/>
			<ErrorMessage message={error} />
			<div class="flex gap-2">
				<Button
					name={step === 'restoring' ? 'Restoring…' : 'Restore'}
					type="submit"
					disabled={step === 'restoring' || !typed.trim()}
				/>
				<Button
					name="Cancel"
					variant="secondary"
					onClick={onClose}
					disabled={step === 'restoring'}
				/>
			</div>
		</form>
	{:else if step === 'restored'}
		<h2 class="text-h3">Device verified</h2>
		<p class="text-body-sm text-secondary">Earlier messages show up here in a moment.</p>
		<Button name="Close" variant="secondary" class="self-start" onClick={onClose} />
	{/if}
</section>
