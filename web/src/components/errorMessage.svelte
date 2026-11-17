<script lang="ts">
	/** Shows nothing when the message is empty. */
	let { message }: { message: string } = $props();
</script>

{#if message}
	<p role="alert" class="rounded-lg bg-cant-go/10 px-3 py-2 text-sm text-cant-go">{message}</p>
{/if}
