<script lang="ts" module>
	export type RSVPStatus = 'going' | 'maybe' | 'cant-go' | 'went' | 'didnt-go';
</script>

<script lang="ts">
	let { status }: { status: RSVPStatus } = $props();

	const variants: Record<RSVPStatus, { label: string; bg: string }> = {
		going: { label: 'Going', bg: 'bg-going' },
		maybe: { label: 'Maybe', bg: 'bg-maybe' },
		'cant-go': { label: "Can't Go", bg: 'bg-cant-go' },
		// Past events stay neutral
		went: { label: 'Went', bg: 'bg-ink-300' },
		'didnt-go': { label: "Didn't go", bg: 'bg-ink-300' }
	};

	let variant = $derived(variants[status]);
</script>

<span
	class="py-0.1 inline-flex items-center rounded-full px-5 text-sm font-semibold whitespace-nowrap text-on-accent {variant.bg}"
>
	{variant.label}
</span>
