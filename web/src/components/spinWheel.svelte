<script lang="ts">
	import Title from './title.svelte';
	import Button from './button.svelte';

	let {
		options,
		title = 'Spin the wheel',
		subtitle = "Can't decide? Let the wheel pick.",
		onResult
	}: {
		/** 2–10 options. Extra options beyond 10 are ignored. */
		options: string[];
		title?: string;
		subtitle?: string;
		onResult?: (option: string) => void;
	} = $props();

	const MIN_OPTIONS = 2;
	const MAX_OPTIONS = 10;

	// Slice colors, in order. 10 distinct colors, so neighbours never match
	// (including the last slice wrapping around to the first).
	const SLICE_COLORS: { fill: string; text: string }[] = [
		{ fill: 'var(--color-fjord-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-amber-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-pine-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-berry-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-frost-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-amber-500)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-pine-500)', text: 'var(--color-frost-50)' },
		{ fill: 'var(--color-ink-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-fjord-500)', text: 'var(--color-frost-50)' },
		{ fill: 'var(--color-berry-500)', text: 'var(--color-frost-50)' }
	];

	const SIZE = 300;
	const CENTER = SIZE / 2;
	const RADIUS = SIZE / 2 - 4;
	const HUB_RADIUS = 18;
	const SPIN_MS = 4500;
	const MAX_LABEL_CHARS = 12;

	const items = $derived(options.slice(0, MAX_OPTIONS));
	const isValid = $derived(items.length >= MIN_OPTIONS);
	const segment = $derived(360 / Math.max(items.length, 1));
	const fontSize = $derived(items.length <= 6 ? 15 : items.length <= 8 ? 13 : 12);

	let rotation = $state(0);
	let spinning = $state(false);
	let result = $state<string | null>(null);
	let pendingIndex: number | null = null;

	function polar(angleDeg: number, r: number) {
		const rad = (angleDeg * Math.PI) / 180;
		return { x: CENTER + r * Math.cos(rad), y: CENTER + r * Math.sin(rad) };
	}

	/** Slice i starts at the top (-90°) and goes clockwise. */
	function slicePath(i: number) {
		const start = -90 + i * segment;
		const end = start + segment;
		const p0 = polar(start, RADIUS);
		const p1 = polar(end, RADIUS);
		const largeArc = segment > 180 ? 1 : 0;
		return `M ${CENTER} ${CENTER} L ${p0.x} ${p0.y} A ${RADIUS} ${RADIUS} 0 ${largeArc} 1 ${p1.x} ${p1.y} Z`;
	}

	function labelTransform(i: number) {
		const mid = -90 + (i + 0.5) * segment;
		const p = polar(mid, (RADIUS + HUB_RADIUS) / 2 + 6);
		return `translate(${p.x} ${p.y}) rotate(${mid})`;
	}

	function shorten(label: string) {
		return label.length > MAX_LABEL_CHARS ? label.slice(0, MAX_LABEL_CHARS - 1) + '…' : label;
	}

	function spin() {
		if (spinning || !isValid) return;

		const index = Math.floor(Math.random() * items.length);
		// Land somewhere inside the slice, not always dead center.
		const jitter = (Math.random() - 0.5) * segment * 0.7;
		// Rotation (mod 360) that puts the slice's middle under the top pointer.
		const target = -(index + 0.5) * segment + jitter;
		const current = ((rotation % 360) + 360) % 360;
		const delta = (((target - current) % 360) + 360) % 360;
		const turns = 5 + Math.floor(Math.random() * 3);

		result = null;
		pendingIndex = index;
		spinning = true;
		rotation += turns * 360 + delta;
	}

	function finishSpin(e: TransitionEvent) {
		if (e.propertyName !== 'transform' || pendingIndex === null) return;
		const winner = items[pendingIndex];
		pendingIndex = null;
		spinning = false;
		result = winner;
		onResult?.(winner);
	}
</script>

<section
	class="flex flex-col items-center gap-4 rounded-2xl border border-default bg-surface p-6 text-center"
>
	<div class="flex flex-col gap-1">
		<Title {title} />
		{#if subtitle}
			<p class="text-secondary">{subtitle}</p>
		{/if}
	</div>

	{#if isValid}
		<div class="relative w-full max-w-72">
			<!-- Pointer -->
			<svg
				viewBox="0 0 20 16"
				class="absolute -top-2 left-1/2 z-10 h-4 w-5 -translate-x-1/2 fill-primary"
				aria-hidden="true"
			>
				<path d="M0 0 H20 L10 16 Z" />
			</svg>

			<svg
				viewBox="0 0 {SIZE} {SIZE}"
				class="block w-full"
				role="img"
				aria-label={'Wheel with options: ' + items.join(', ')}
			>
				<g
					class="wheel"
					style:transform="rotate({rotation}deg)"
					style:transition-duration="{SPIN_MS}ms"
					ontransitionend={finishSpin}
				>
					{#each items as item, i (i)}
						{@const color = SLICE_COLORS[i % SLICE_COLORS.length]}
						<path
							d={slicePath(i)}
							fill={color.fill}
							stroke="var(--color-surface)"
							stroke-width="3"
							stroke-linejoin="round"
						/>
						<text
							transform={labelTransform(i)}
							fill={color.text}
							font-size={fontSize}
							font-weight="600"
							text-anchor="middle"
							dominant-baseline="central"
						>
							<title>{item}</title>
							{shorten(item)}
						</text>
					{/each}
				</g>
				<circle
					cx={CENTER}
					cy={CENTER}
					r={HUB_RADIUS}
					fill="var(--color-surface)"
					stroke="var(--color-default)"
					stroke-width="2"
				/>
			</svg>
		</div>

		<p class="min-h-6 font-semibold" aria-live="polite">
			{#if result}
				{result}!
			{/if}
		</p>

		<Button
			name={spinning ? 'Spinning…' : result ? 'Spin again!' : 'Spin!'}
			onClick={spin}
			disabled={spinning}
		/>
	{:else}
		<p class="text-secondary">Add at least {MIN_OPTIONS} options to spin the wheel.</p>
	{/if}
</section>

<style>
	.wheel {
		transform-origin: 150px 150px;
		transition-property: transform;
		transition-timing-function: cubic-bezier(0.15, 0.85, 0.25, 1);
	}

	@media (prefers-reduced-motion: reduce) {
		.wheel {
			transition-duration: 600ms !important;
		}
	}
</style>
