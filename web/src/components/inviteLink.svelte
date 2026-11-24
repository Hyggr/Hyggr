<script lang="ts">
	import Check from '@iconify-svelte/akar-icons/check';
	import Copy from '@iconify-svelte/akar-icons/copy';
	import type { ReportErrors } from '../lib/eventRoom.svelte.ts';
	import Button from './button.svelte';
	import InputField from './inputField.svelte';

	/** The event's invite link, with a button that copies it. */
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

<div class="flex items-end gap-2">
	<InputField
		label="Invite link"
		bold
		readonly
		value={link}
		onfocus={(e) => e.currentTarget.select()}
		class="min-w-0 flex-1"
	/>
	<Button
		variant="secondary"
		onClick={copy}
		ariaLabel={copied ? 'Invite link copied' : 'Copy invite link'}
		class="shrink-0 py-2.5"
	>
		{#if copied}
			<Check class="h-5 w-5 text-going" /> Copied
		{:else}
			<Copy class="h-5 w-5" /> Copy
		{/if}
	</Button>
</div>
