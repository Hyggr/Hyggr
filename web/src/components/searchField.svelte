<script lang="ts">
	import Search from '@iconify-svelte/akar-icons/search';
	let {
		showSearchIcon = false,
		type = 'text',
		value = $bindable(''),
		label,
		placeholder = 'Write here',
		maxlength
	}: {
		showSearchIcon?: boolean;
		type?: string;
		value?: string;
		/** What the field is for, read by screen readers (and found by tests), e.g. "Username". */
		label?: string;
		placeholder?: string;
		maxlength?: number;
	} = $props();
</script>

<div class="flex w-full flex-row">
	<input
		{type}
		bind:value
		aria-label={label}
		class="w-full rounded-md border-default bg-subtle pl-2 text-body-lg placeholder:text-secondary placeholder:italic"
		{placeholder}
		{maxlength}
	/>
	{#if showSearchIcon}
		<Search class="relative h-10 w-10 p-1" />
	{/if}
</div>
