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

<!-- The field's label is only for screen readers. gap-1 is about one space. -->
<div class="flex items-center gap-1">
	<Button
		variant="link"
		onClick={copy}
		ariaLabel={copied ? 'Invite link copied' : 'Copy invite link'}
		class="shrink-0"
	>
		{#if copied}
			<Check class="-mr-1 -ml-0.5 h-4 w-4" /> Copied:
		{:else}
			<!-- The icon has empty space on its left: pulled in, it lines up with "+ Add participant".
			     -mr-1 halves the button's gap between icon and text. -->
			<Copy class="-mr-1 -ml-0.5 h-4 w-4" /> Copy invite link:
		{/if}
	</Button>
	<InputField
		label="Invite link"
		hideLabel
		borderless
		readonly
		value={link}
		onfocus={(e) => e.currentTarget.select()}
		class="min-w-0 flex-1"
	/>
</div>
