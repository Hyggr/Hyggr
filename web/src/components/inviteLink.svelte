<script lang="ts">
	import Check from '@iconify-svelte/akar-icons/check';
	import Copy from '@iconify-svelte/akar-icons/copy';
	import type { ReportErrors } from '../lib/eventRoom.svelte.ts';
	import Button from './button.svelte';
	import InputField from './inputField.svelte';

	/** The event's invite link. Tapping it, or the button beside it, copies it. */
	let { link, reportErrors }: { link: string; reportErrors: ReportErrors } = $props();

	let copied = $state(false);
	let copiedTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => clearTimeout(copiedTimer));

	async function copy() {
		await reportErrors(async () => {
			await navigator.clipboard.writeText(link);
			copied = true;
			clearTimeout(copiedTimer);
			copiedTimer = setTimeout(() => (copied = false), 2000);
		});
	}
</script>

<div class="flex items-center gap-2">
	<Button variant="secondary" size="small" onClick={copy} class="shrink-0">
		{#if copied}
			<Check class="h-4 w-4 text-going" aria-hidden="true" /> Copied
		{:else}
			<Copy class="h-4 w-4 text-accent-primary" aria-hidden="true" /> Copy invite link
		{/if}
	</Button>
	<InputField
		label="Invite link"
		hideLabel
		borderless
		readonly
		value={link}
		onclick={copy}
		class="min-w-0 flex-1"
	/>
</div>
