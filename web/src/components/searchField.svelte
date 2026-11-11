<script lang="ts">
	import Search from '@iconify-svelte/akar-icons/search';
	let { showSearchIcon=false, type="text" }: { showSearchIcon?: boolean, type?: string } = $props();
</script>

<div class="flex w-full flex-row">
	<input
		{type}
		class="w-full rounded-xl border-default bg-subtle pl-2 text-2xl"
		placeholder="Write here"
	/>
	{#if showSearchIcon}
		<Search class="relative h-10 w-10 p-1" />
	{/if}
</div>
