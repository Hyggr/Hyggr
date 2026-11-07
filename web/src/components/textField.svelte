<script lang="ts">
	let { text }: { text: string } = $props();
</script>

<div class="w-8 justify-items-center rounded-xl border-2 border-default bg-surface">
	<h1 class="text-2xl">{text}</h1>
</div>
