<script lang="ts">
	import { setMyName, type ReportErrors } from '../lib/eventRoom.svelte.ts';
	import InputField from './inputField.svelte';

	/** Your name in the event: edited here, saved on Enter or when leaving the field. */
	let { myName, reportErrors }: { myName: string; reportErrors: ReportErrors } = $props();

	let name = $state('');
	let saved = $state(false);
	$effect(() => {
		// Follow the stored name until the user starts typing.
		const stored = myName;
		if (document.activeElement?.id !== 'your-name') name = stored;
	});

	async function save(e?: SubmitEvent) {
		e?.preventDefault();
		if (name.trim() === myName) return;
		saved = false;
		await reportErrors(async () => {
			await setMyName(name);
			saved = true;
		});
	}
</script>

<form onsubmit={save} class="flex flex-col gap-2">
	<InputField
		label="Your name"
		bold
		id="your-name"
		bind:value={name}
		onblur={() => save()}
		oninput={() => (saved = false)}
		maxlength={80}
		autocomplete="nickname"
		class="w-1/2 min-w-40"
	/>
	{#if saved}
		<span class="text-body-sm text-going">Saved. Your name is changed in all your events.</span>
	{/if}
</form>
