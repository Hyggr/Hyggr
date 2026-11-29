<script lang="ts">
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import ChevronRight from '@iconify-svelte/akar-icons/chevron-right';
	import type { SvelteSet } from 'svelte/reactivity';
	import Button from '../../components/button.svelte';
	import { formatClock, formatDay } from '../../lib/format.ts';
	import {
		dayCount,
		formatSlots,
		parseSlotId,
		slotId,
		slotsPerDay,
		slotStart,
		type Answer,
		type Availability
	} from './availability.ts';

	/**
	 * The days offered, as a list for whole days or as a grid (days across,
	 * times down) for times.
	 * - edit: tap or drag over slots to mark them in `selected`; tap a day's
	 *   name to mark or clear the whole day.
	 * - heat: the darker a slot, the more people are free then. Tapping one
	 *   sets `focused`, so the message can say who.
	 * The grid shows a week at a time, so it fits on a phone.
	 */
	let {
		av,
		mode,
		selected,
		free,
		answered = 0,
		focused = $bindable(null)
	}: {
		av: Availability;
		mode: 'edit' | 'heat';
		/** The slots marked, when editing. */
		selected?: SvelteSet<string>;
		/** Who's free in each slot, for the heat view. */
		free?: Map<string, Answer[]>;
		/** How many have answered, for the heat view. */
		answered?: number;
		/** The slot tapped in the heat view. */
		focused?: string | null;
	} = $props();

	const PAGE = 7;
	let page = $state(0);
	const pages = $derived(Math.ceil(dayCount(av) / PAGE));
	const allDays = $derived(Array.from({ length: dayCount(av) }, (_, d) => d));
	const days = $derived(allDays.slice(page * PAGE, page * PAGE + PAGE));
	const rows = $derived(Array.from({ length: slotsPerDay(av) }, (_, s) => s));

	const weekday = new Intl.DateTimeFormat(undefined, { weekday: 'short' });
	const dayOfMonth = new Intl.DateTimeFormat(undefined, { day: 'numeric' });

	const count = (id: string) => free?.get(id)?.length ?? 0;

	// Steps of the heat colour; the last is everyone who answered.
	const HEAT = [
		'bg-subtle',
		'bg-going/20',
		'bg-going/40',
		'bg-going/60',
		'bg-going/80',
		'bg-going'
	];
	/** Which step of HEAT a slot gets. */
	function heatLevel(id: string): number {
		const n = count(id);
		if (!n || !answered) return 0;
		return Math.max(1, Math.round((n / answered) * (HEAT.length - 1)));
	}

	/** The darker heat steps, which need light text (dark text in the dark theme). */
	const dark = (id: string) => heatLevel(id) >= HEAT.length - 2;

	function cellClass(id: string): string {
		if (mode === 'edit') {
			return selected?.has(id) ? 'bg-accent-primary' : 'bg-subtle';
		}
		return (
			HEAT[heatLevel(id)] + (focused === id ? ' outline-2 outline-primary -outline-offset-2' : '')
		);
	}

	function label(day: number, slot: number): string {
		const when = formatSlots(av, day, slot, slot + 1);
		if (mode === 'edit') return when;
		return `${when}: ${count(slotId(day, slot))} of ${answered} free`;
	}

	// Painting: the first slot pressed decides whether the drag marks or clears.
	let painting = false;
	let paintValue = true;
	/** The slot painted last, as [day, slot]. */
	let last: [number, number] | null = null;

	function mark(id: string, on: boolean) {
		if (on) selected?.add(id);
		else selected?.delete(id);
	}

	/**
	 * Paints the slot and those on a line back to the one painted last: a fast
	 * swipe skips over slots between two pointer events.
	 */
	function paint(id: string) {
		const [d, s] = parseSlotId(id);
		const [ld, ls] = last ?? [d, s];
		const steps = Math.max(Math.abs(d - ld), Math.abs(s - ls));
		for (let i = 0; i <= steps; i++) {
			const t = steps ? i / steps : 1;
			const between = slotId(Math.round(ld + (d - ld) * t), Math.round(ls + (s - ls) * t));
			mark(between, paintValue);
		}
		last = [d, s];
	}

	/** The slot under the pointer, if it's one of this grid's (not another message's). */
	function slotAt(grid: HTMLElement, x: number, y: number) {
		const el = document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-slot]');
		return el && grid.contains(el) ? el.dataset.slot : undefined;
	}

	function onPointerDown(e: PointerEvent) {
		// Only the main button or the first finger paints, not a right-click or a second finger.
		if (mode !== 'edit' || !selected || e.button !== 0 || !e.isPrimary) return;
		const id = (e.target as HTMLElement).closest<HTMLElement>('[data-slot]')?.dataset.slot;
		if (!id) return;
		e.preventDefault();
		painting = true;
		paintValue = !selected.has(id);
		last = null;
		paint(id);
		// Keeps the move events coming here while the finger drags over other slots.
		(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
	}

	function onPointerMove(e: PointerEvent) {
		if (!painting) return;
		const id = slotAt(e.currentTarget as HTMLElement, e.clientX, e.clientY);
		if (id) paint(id);
	}

	const stopPainting = () => (painting = false);

	// In the grid, a click with detail 0 comes from the keyboard; pointers
	// already painted on pointerdown. Whole days are only tapped, not painted,
	// so the list scrolls like the rest of the chat.
	function onSlotClick(e: MouseEvent, id: string) {
		if (mode === 'heat') {
			focused = focused === id ? null : id;
		} else if ((av.kind === 'days' || e.detail === 0) && selected) {
			mark(id, !selected.has(id));
		}
	}

	function toggleDay(day: number) {
		if (!selected) return;
		const ids = rows.map((s) => slotId(day, s));
		const all = ids.every((id) => selected.has(id));
		for (const id of ids) mark(id, !all);
	}
</script>

{#snippet dayName(date: Date)}
	<span>{weekday.format(date)}</span>
	<span class="text-label-sm text-primary">{dayOfMonth.format(date)}</span>
{/snippet}

{#if av.kind === 'days'}
	<ul class="flex flex-col gap-1">
		{#each allDays as d (d)}
			{@const id = slotId(d, 0)}
			{@const on = mode === 'edit' && !!selected?.has(id)}
			<li>
				<button
					type="button"
					data-slot={id}
					aria-pressed={mode === 'edit' ? on : focused === id}
					aria-label={label(d, 0)}
					onclick={(e) => onSlotClick(e, id)}
					class={'flex w-full items-center justify-between gap-3 rounded-md px-3 py-2 text-left ' +
						cellClass(id) +
						(on || (mode === 'heat' && dark(id)) ? ' text-on-accent' : '')}
				>
					<span class="text-label-sm">{formatDay(slotStart(av, d, 0))}</span>
					{#if mode === 'heat'}
						<span class="text-body-sm">{count(id)} of {answered}</span>
					{:else}
						<span class="text-body-sm">{on ? 'I can' : ''}</span>
					{/if}
				</button>
			</li>
		{/each}
	</ul>
{:else}
	<div class="flex flex-col gap-2">
		{#if pages > 1}
			<div class="flex items-center justify-between gap-2">
				<Button
					variant="icon"
					ariaLabel="Earlier days"
					disabled={page === 0}
					onClick={() => page--}
				>
					<ChevronLeft class="h-4 w-4" aria-hidden="true" />
				</Button>
				<span class="text-body-sm text-secondary">
					{formatDay(slotStart(av, days[0], 0))} – {formatDay(
						slotStart(av, days[days.length - 1], 0)
					)}
				</span>
				<Button
					variant="icon"
					ariaLabel="Later days"
					disabled={page === pages - 1}
					onClick={() => page++}
				>
					<ChevronRight class="h-4 w-4" aria-hidden="true" />
				</Button>
			</div>
		{/if}
		<div
			class={'grid gap-0.5' + (mode === 'edit' ? ' select-none' : '')}
			style="grid-template-columns: auto repeat({days.length}, minmax(0, 1fr))"
			role="group"
			aria-label={mode === 'edit' ? 'Times you can make' : 'Who is free when'}
			onpointerdown={onPointerDown}
			onpointermove={onPointerMove}
			onpointerup={stopPainting}
			onpointercancel={stopPainting}
		>
			<span></span>
			{#each days as d (d)}
				{@const date = slotStart(av, d, 0)}
				{#if mode === 'edit'}
					<button
						type="button"
						onclick={() => toggleDay(d)}
						aria-label="Mark all of {formatDay(date)}"
						class="flex flex-col items-center rounded-md py-1 text-caption text-secondary hover:bg-subtle"
					>
						{@render dayName(date)}
					</button>
				{:else}
					<span class="flex flex-col items-center py-1 text-caption text-secondary">
						{@render dayName(date)}
					</span>
				{/if}
			{/each}
			{#each rows as s (s)}
				<span class="-mt-2 pr-1 text-right text-caption text-secondary">
					{formatClock(slotStart(av, days[0], s))}
				</span>
				{#each days as d (d)}
					{@const id = slotId(d, s)}
					<button
						type="button"
						data-slot={id}
						aria-pressed={mode === 'edit' ? !!selected?.has(id) : focused === id}
						aria-label={label(d, s)}
						onclick={(e) => onSlotClick(e, id)}
						class={'h-7 rounded-sm ' + cellClass(id) + (mode === 'edit' ? ' touch-none' : '')}
					></button>
				{/each}
			{/each}
		</div>
	</div>
{/if}
