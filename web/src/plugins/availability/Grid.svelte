<script lang="ts">
	import Check from '@iconify-svelte/akar-icons/check';
	import ChevronLeft from '@iconify-svelte/akar-icons/chevron-left';
	import ChevronRight from '@iconify-svelte/akar-icons/chevron-right';
	import type { SvelteSet } from 'svelte/reactivity';
	import Button from '../../components/button.svelte';
	import { formatClock, formatDay } from '../../lib/format.ts';
	import {
		dayCount,
		formatSlots,
		parseSlotId,
		SLOT_MINUTES,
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
	 *   sets `focused`, so the message can say who. With `onToggle`, tapping a
	 *   whole day marks or clears it in your answer, like voting in a poll,
	 *   and its count beside it only sets `focused`.
	 * The grid shows a week at a time, so it fits on a phone.
	 */
	let {
		av,
		mode,
		selected,
		free,
		answered = 0,
		focused = $bindable(null),
		mine,
		onToggle,
		page = $bindable(0),
		lastPage = $bindable(true)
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
		/** Your slots, shown ticked in the heat view when it takes `onToggle`. */
		mine?: ReadonlySet<string>;
		/** Marks or clears a whole day in your answer, from the heat view. Days only. */
		onToggle?: (id: string) => void;
		/** The week shown in the times grid, from 0. */
		page?: number;
		/** Set by the grid: whether the last week is shown (always, for whole days). */
		lastPage?: boolean;
	} = $props();

	const PAGE = 7;
	const pages = $derived(av.kind === 'days' ? 1 : Math.ceil(dayCount(av) / PAGE));
	const allDays = $derived(Array.from({ length: dayCount(av) }, (_, d) => d));
	const days = $derived(allDays.slice(page * PAGE, page * PAGE + PAGE));
	$effect.pre(() => {
		// Fewer days after a change can leave the week shown past the last one.
		if (page > pages - 1) page = pages - 1;
		lastPage = page >= pages - 1;
	});
	const rows = $derived(Array.from({ length: slotsPerDay(av) }, (_, s) => s));

	/**
	 * The grid's rows, one per time of day in your timezone, with each day's
	 * slot at that time. Usually every day starts at the same time. But across
	 * a daylight-saving change, when you're in another timezone than the
	 * organiser, some days start an hour earlier or later; those are drawn an
	 * hour higher or lower, with a gap where they have no slot.
	 */
	const timeRows = $derived.by(() => {
		if (av.kind !== 'times') return [];
		const byMinute = new Map<number, Map<number, number>>();
		let ref: number | undefined;
		for (const d of days) {
			const first = slotStart(av, d, 0);
			let start = first.getHours() * 60 + first.getMinutes();
			// Measured from the first day's start, so a day starting at 23:00 is an
			// hour before one starting at 00:00, not 23 hours after.
			ref ??= start;
			if (start - ref > 12 * 60) start -= 24 * 60;
			else if (ref - start > 12 * 60) start += 24 * 60;
			for (const s of rows) {
				const minute = start + s * SLOT_MINUTES;
				const slots = byMinute.get(minute) ?? new Map<number, number>();
				byMinute.set(minute, slots.set(d, s));
			}
		}
		return [...byMinute].sort(([a], [b]) => a - b).map(([minute, slots]) => ({ minute, slots }));
	});
	const rowOf = $derived(
		new Map(timeRows.flatMap((row, i) => [...row.slots].map(([d, s]) => [slotId(d, s), i])))
	);
	/**
	 * A row's time, e.g. "17:30". Minutes run on into the next day, or back
	 * into the day before when negative.
	 */
	const rowLabel = (minute: number) => formatClock(new Date(2000, 0, 1, 0, minute));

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
	/** Where the slot painted last is drawn, as [day, row]. */
	let last: [number, number] | null = null;

	function mark(id: string, on: boolean) {
		if (on) selected?.add(id);
		else selected?.delete(id);
	}

	/**
	 * Paints the slot and those on a line back to the one painted last: a fast
	 * swipe skips over slots between two pointer events. The line is drawn
	 * through the rows as they're shown, which can differ from the slot numbers.
	 */
	function paint(id: string) {
		const [d] = parseSlotId(id);
		const r = rowOf.get(id);
		if (r === undefined) return;
		const [ld, lr] = last ?? [d, r];
		const steps = Math.max(Math.abs(d - ld), Math.abs(r - lr));
		for (let i = 0; i <= steps; i++) {
			const t = steps ? i / steps : 1;
			const day = Math.round(ld + (d - ld) * t);
			const slot = timeRows[Math.round(lr + (r - lr) * t)]?.slots.get(day);
			if (slot !== undefined) mark(slotId(day, slot), paintValue);
		}
		last = [d, r];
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

{#if av.kind === 'days' && mode === 'heat' && onToggle}
	<ul class="flex flex-col gap-1">
		{#each allDays as d (d)}
			{@const id = slotId(d, 0)}
			{@const on = !!mine?.has(id)}
			{@const day = formatDay(slotStart(av, d, 0))}
			<li
				class={'flex items-stretch rounded-md ' +
					cellClass(id) +
					(dark(id) ? ' text-on-accent' : '')}
			>
				<button
					type="button"
					data-slot={id}
					aria-pressed={on}
					aria-label={label(d, 0)}
					onclick={() => onToggle(id)}
					class="flex flex-1 items-center gap-3 rounded-md py-2 pl-3 text-left"
				>
					<span
						aria-hidden="true"
						class={'flex size-5 shrink-0 items-center justify-center rounded-sm border-2 text-on-accent ' +
							(on ? 'border-accent-primary bg-accent-primary' : 'border-default bg-surface')}
					>
						{#if on}
							<Check class="size-3.5" />
						{/if}
					</span>
					<span class="text-label-sm">{day}</span>
				</button>
				<button
					type="button"
					aria-label="Who can make {day}"
					aria-expanded={focused === id}
					onclick={() => (focused = focused === id ? null : id)}
					class="flex items-center gap-1 rounded-md py-2 pr-2 pl-3 text-body-sm"
				>
					{count(id)} of {answered}
					<ChevronRight class="size-4" aria-hidden="true" />
				</button>
			</li>
		{/each}
	</ul>
{:else if av.kind === 'days'}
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
			{#each timeRows as row (row.minute)}
				<span class="-mt-2 pr-1 text-right text-caption text-secondary">
					{rowLabel(row.minute)}
				</span>
				{#each days as d (d)}
					{@const s = row.slots.get(d)}
					{#if s === undefined}
						<span></span>
					{:else}
						{@const id = slotId(d, s)}
						<button
							type="button"
							data-slot={id}
							aria-pressed={mode === 'edit' ? !!selected?.has(id) : focused === id}
							aria-label={label(d, s)}
							onclick={(e) => onSlotClick(e, id)}
							class={'h-7 rounded-sm ' + cellClass(id) + (mode === 'edit' ? ' touch-none' : '')}
						></button>
					{/if}
				{/each}
			{/each}
		</div>
	</div>
{/if}
