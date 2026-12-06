<script lang="ts" module>
	/** One spin: which slice it lands on, and how. The same spin looks the same everywhere. */
	export interface WheelSpin {
		/** The winning option's index. */
		index: number;
		/** Where in the slice it stops, in whole degrees from its middle. */
		jitter: number;
		/** Full turns before it stops. */
		turns: number;
	}

	/**
	 * A random spin over `count` options. Whole numbers only, so it can be stored
	 * in a Matrix event (they can't hold decimals).
	 */
	export function randomSpin(count: number): WheelSpin {
		const random = new Uint32Array(1);
		crypto.getRandomValues(random);
		return {
			index: random[0] % count,
			// Land somewhere inside the slice, not always dead center.
			jitter: Math.round((Math.random() - 0.5) * (360 / count) * 0.7),
			turns: 5 + Math.floor(Math.random() * 3)
		};
	}
</script>

<script lang="ts">
	import { tick, untrack, type Snippet } from 'svelte';
	import Title from './title.svelte';
	import Button from './button.svelte';

	let {
		options,
		title = 'Spin the wheel',
		subtitle = "Can't decide? Let the wheel pick.",
		onResult,
		spin: fixed = null,
		play = false,
		actions
	}: {
		/** 2–10 options. Extra options beyond 10 are ignored. */
		options: string[];
		title?: string;
		subtitle?: string;
		onResult?: (option: string) => void;
		/**
		 * A result decided elsewhere, e.g. in a wheel posted in the chat. The wheel
		 * then shows it, without a Spin button. Without it, Spin picks a result here.
		 */
		spin?: WheelSpin | null;
		/** With `spin`: spin to it when the wheel appears, instead of showing it at once. */
		play?: boolean;
		/** Shown in the box under the result, e.g. a chat wheel's own controls. */
		actions?: Snippet;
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
		{ fill: 'var(--color-sand-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-amber-500)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-pine-500)', text: 'var(--color-sand-50)' },
		{ fill: 'var(--color-ink-300)', text: 'var(--color-ink-900)' },
		{ fill: 'var(--color-fjord-500)', text: 'var(--color-sand-50)' },
		{ fill: 'var(--color-berry-500)', text: 'var(--color-sand-50)' }
	];

	const SIZE = 300;
	const CENTER = SIZE / 2;
	const RADIUS = SIZE / 2 - 4;
	const HUB_RADIUS = 18;
	const SPIN_MS = 4500;
	// Room for a label along its slice, from the hub to the rim, in SVG units.
	const LABEL_LENGTH = RADIUS - HUB_RADIUS - 20;
	const LINE_HEIGHT = 1.15;

	const items = $derived(options.slice(0, MAX_OPTIONS));
	const isValid = $derived(items.length >= MIN_OPTIONS);
	const segment = $derived(360 / Math.max(items.length, 1));
	const fontSize = $derived(items.length <= 6 ? 18 : items.length <= 8 ? 16 : 14);

	let rotation = $state(0);
	let spinning = $state(false);
	let result = $state<string | null>(null);
	let pendingIndex: number | null = null;
	let wheel = $state<SVGGElement>();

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

	// Labels wrap onto as many lines as fit across the slice where they're drawn.
	const charsPerLine = $derived(Math.floor(LABEL_LENGTH / (fontSize * 0.6)));
	const maxLines = $derived.by(() => {
		const r = (RADIUS + HUB_RADIUS) / 2 + 6;
		const across = 2 * r * Math.sin((Math.min(segment, 180) * Math.PI) / 360);
		return Math.max(1, Math.min(4, Math.floor((across * 0.75) / (fontSize * LINE_HEIGHT))));
	});

	/** A label split into lines at spaces, breaking long words, with … if it doesn't fit. */
	function wrap(label: string): string[] {
		const lines: string[] = [];
		let line = '';
		for (let word of label.trim().split(/\s+/)) {
			while (word.length > charsPerLine) {
				if (line) lines.push(line);
				lines.push(word.slice(0, charsPerLine));
				word = word.slice(charsPerLine);
				line = '';
			}
			if (!line) line = word;
			else if (line.length + 1 + word.length <= charsPerLine) line += ' ' + word;
			else {
				lines.push(line);
				line = word;
			}
		}
		if (line) lines.push(line);
		if (lines.length <= maxLines) return lines;
		const kept = lines.slice(0, maxLines);
		kept[maxLines - 1] = kept[maxLines - 1].slice(0, charsPerLine - 1) + '…';
		return kept;
	}

	/** Rotation (mod 360) that puts the spin's slice under the top pointer. */
	const target = (s: WheelSpin) => -(s.index + 0.5) * segment + s.jitter;

	function animate(s: WheelSpin) {
		const current = ((rotation % 360) + 360) % 360;
		const delta = (((target(s) - current) % 360) + 360) % 360;
		result = null;
		pendingIndex = s.index;
		spinning = true;
		rotation += s.turns * 360 + delta;
	}

	/** Back to the start without animating, then the same spin again. */
	async function replay(s: WheelSpin) {
		rotation = 0;
		result = null;
		await tick();
		// Make the browser apply the jump back before the spin starts, so the
		// spin goes from 0 and the jump itself doesn't animate.
		if (wheel) getComputedStyle(wheel).transform;
		animate(s);
	}

	function spin() {
		if (spinning || !isValid) return;
		animate(randomSpin(items.length));
	}

	// A fixed result: spin to it when the wheel appears, or show it straight away.
	// The parent may hand over an equal copy whenever it re-renders (e.g. the
	// chat on every sync), so only a spin with other values counts as new, and
	// only the first one may play.
	let shownKey: string | null = null;
	$effect(() => {
		const s = fixed;
		if (!s || s.index >= items.length) return;
		const key = `${s.index}/${s.jitter}/${s.turns}/${items.length}`;
		if (key === shownKey) return;
		const first = shownKey === null;
		shownKey = key;
		if (first && untrack(() => play)) {
			replay(s);
		} else {
			// Not spinning, so no transition: it's just drawn at the result.
			rotation = target(s);
			result = items[s.index];
		}
	});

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
	class="flex flex-col items-center gap-4 rounded-md border border-default bg-surface p-6 text-center"
>
	<div class="flex flex-col gap-1">
		<Title {title} />
		{#if subtitle}
			<p class="text-secondary">{subtitle}</p>
		{/if}
	</div>

	{#if isValid}
		<div class="relative w-full max-w-48">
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
				<!-- Animated only while spinning (the "spinning" class), so a wheel drawn at
				     its result never turns, whatever the motion settings. -->
				<g
					bind:this={wheel}
					class={'wheel' + (spinning ? ' spinning' : '')}
					style:transform="rotate({rotation}deg)"
					style:--spin-ms="{SPIN_MS}ms"
					ontransitionend={finishSpin}
				>
					{#each items as item, i (i)}
						{@const color = SLICE_COLORS[i % SLICE_COLORS.length]}
						{@const lines = wrap(item)}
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
							{#each lines as line, l (l)}
								<tspan x="0" dy="{l ? LINE_HEIGHT : (-(lines.length - 1) / 2) * LINE_HEIGHT}em"
									>{line}</tspan
								>
							{/each}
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

		<p class="min-h-6 text-label" aria-live="polite">
			{#if result}
				{result}!
			{/if}
		</p>

		{#if !fixed}
			<Button
				name={spinning ? 'Spinning…' : result ? 'Spin again!' : 'Spin!'}
				onClick={spin}
				disabled={spinning}
			/>
		{/if}
		{@render actions?.()}
	{:else}
		<p class="text-secondary">Add at least {MIN_OPTIONS} options to spin the wheel.</p>
	{/if}
</section>

<style>
	.wheel {
		transform-origin: 150px 150px;
	}

	.wheel.spinning {
		transition-property: transform;
		transition-duration: var(--spin-ms);
		transition-timing-function: cubic-bezier(0.15, 0.85, 0.25, 1);
	}

	@media (prefers-reduced-motion: reduce) {
		.wheel.spinning {
			transition-duration: 600ms;
		}
	}
</style>
