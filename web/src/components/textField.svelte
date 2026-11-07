<script lang="ts">
    import Search from '@iconify-svelte/akar-icons/search';
    let { searchIcon }: { searchIcon: boolean } = $props();
</script>

<div class="flex flex-row w-full ">
    <input type="text" class="text-2xl w-full rounded-xl pl-2 border-default bg-subtle" placeholder="Write here" />
    {#if searchIcon}
        <Search class="h-10 w-10 p-1 relative" />
    {/if}
</div>