<script lang="ts" module>
	export type RSVPStatus = 'going' | 'maybe' | 'cant-go' | 'went' | 'didnt-go';

	/** How each answer is written, shared by the badge, the picker and lists. */
	export const RSVP_LABELS: Record<RSVPStatus, string> = {
		going: 'Going',
		maybe: 'Maybe',
		'cant-go': "Can't Go",
		went: 'Went',
		'didnt-go': "Didn't go"
	};
</script>

<script lang="ts">
	let { status }: { status: RSVPStatus } = $props();

	const variants: Record<RSVPStatus, { label: string; bg: string }> = {
		going: { label: RSVP_LABELS.going, bg: 'bg-going' },
		maybe: { label: RSVP_LABELS.maybe, bg: 'bg-maybe' },
		'cant-go': { label: RSVP_LABELS['cant-go'], bg: 'bg-cant-go' },
		// Past events stay neutral
		went: { label: RSVP_LABELS.went, bg: 'bg-ink-300' },
		'didnt-go': { label: RSVP_LABELS['didnt-go'], bg: 'bg-ink-300' }
	};

	let variant = $derived(variants[status]);
</script>

<span
	class="py-0.1 inline-flex items-center rounded-full px-5 text-sm font-semibold whitespace-nowrap text-on-accent {variant.bg}"
>
	{variant.label}
</span>
