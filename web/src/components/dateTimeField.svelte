<script lang="ts">
	import Button from './button.svelte';
	import InputField from './inputField.svelte';

	let {
		date = $bindable(''),
		time = $bindable(''),
		disabled = false,
		onChange
	}: {
		/** As an <input type="date"> gives it, e.g. "2026-12-24"; "" for not decided. */
		date?: string;
		/** As an <input type="time"> gives it, e.g. "18:30"; "" for not decided. */
		time?: string;
		disabled?: boolean;
		/** Called when either changes, e.g. to hide an error. */
		onChange?: () => void;
	} = $props();

	function clear() {
		date = '';
		time = '';
		onChange?.();
	}
</script>

<div class="flex flex-col gap-2">
	<div class="flex flex-wrap gap-4">
		<InputField
			label="Date"
			type="date"
			bind:value={date}
			oninput={onChange}
			{disabled}
			class="min-w-40 flex-1"
		/>
		<InputField
			label="Time"
			type="time"
			bind:value={time}
			oninput={onChange}
			{disabled}
			class="min-w-32 flex-1"
		/>
	</div>
	<div class="flex items-start justify-between gap-3">
		<span class="text-body-sm text-secondary">Leave both empty if it isn't decided yet.</span>
		{#if date || time}
			<Button variant="link" name="Clear" onClick={clear} {disabled} class="shrink-0" />
		{/if}
	</div>
</div>
