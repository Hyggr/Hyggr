<script lang="ts">
	import Search from '@iconify-svelte/akar-icons/search';
	let {
		showSearchIcon = false,
		type = 'text',
		value = $bindable('')
	}: { showSearchIcon?: boolean; type?: string; value?: string } = $props();
</script>

<div class="flex w-full flex-row">
	<input
		{type}
		bind:value
		class="w-full rounded-md border-default bg-subtle pl-2 text-body-lg placeholder:text-secondary placeholder:italic"
		placeholder="Write here"
	/>
	{#if showSearchIcon}
		<Search class="relative h-10 w-10 p-1" />
	{/if}
</div>
