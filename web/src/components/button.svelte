<script lang="ts">
	let {
		name,
		onClick,
		ariaLabel
	}: { name: string; onClick: () => void; ariaLabel: string | undefined } = $props();
</script>

<button
	onclick={onClick}
	class="rounded-xl border border-none bg-accent-primary p-2 text-on-accent"
	aria-label={ariaLabel ?? ''}
>
	{name}
</button>
