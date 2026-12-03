<script lang="ts">
	import { errorMessage } from '../../lib/errors.ts';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import SelectField from '../../components/selectField.svelte';
	import Tabs from '../../components/tabs.svelte';
	import {
		buildAvailability,
		datesBetween,
		DEFAULT_TITLE,
		hourClock,
		localDate,
		MAX_DAYS,
		type Availability,
		type FormInput
	} from './availability.ts';
	import { formatDay } from '../../lib/format.ts';

	/**
	 * The fields for asking when people are free, or changing what was asked:
	 * whole days, or times on some days. You pick the first and last day, then
	 * can leave out days in between. Times are whole hours, picked from lists,
	 * since some phones ignore a time field's step.
	 */
	let {
		initial,
		lockKind = false,
		submitName,
		busy,
		onsubmit,
		oncancel
	}: {
		/** Read once, when the form is made. */
		initial: FormInput;
		/** Whether the kind (whole days or times) is fixed, e.g. when changing a message. */
		lockKind?: boolean;
		submitName: string;
		busy: boolean;
		/** Sends it. A rejection is shown in the form. */
		onsubmit: (av: Availability) => Promise<void>;
		oncancel: () => void;
	} = $props();

	// svelte-ignore state_referenced_locally
	const start = initial;
	const startRange = datesBetween(start.dates[0] ?? '', start.dates.at(-1) ?? '');

	let title = $state(start.title);
	let kind = $state(start.kind);
	let from = $state(start.dates[0] ?? '');
	let to = $state(start.dates.at(-1) ?? '');
	let skipped = $state<string[]>(
		typeof startRange === 'string' ? [] : startRange.filter((d) => !start.dates.includes(d))
	);
	let fromTime = $state(start.fromTime);
	let toTime = $state(start.toTime);
	let error = $state('');

	const range = $derived(datesBetween(from, to));
	const dates = $derived(typeof range === 'string' ? [] : range);
	const chosen = $derived(dates.filter((d) => !skipped.includes(d)));

	// 00:00 to 24:00: a window starts by 23:00 and ends from 01:00.
	const hours = Array.from({ length: 25 }, (_, h) => ({
		value: hourClock(h),
		label: hourClock(h)
	}));
	const fromHours = hours.slice(0, -1);
	const toHours = hours.slice(1);

	/** A new first or last day: start again with every day in between. */
	function onRangeInput() {
		error = '';
		skipped = [];
	}

	function toggle(date: string) {
		skipped = skipped.includes(date) ? skipped.filter((d) => d !== date) : [...skipped, date];
		error = '';
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		if (typeof range === 'string') {
			error = range;
			return;
		}
		const av = buildAvailability({ title, kind, dates: chosen, fromTime, toTime });
		if (typeof av === 'string') {
			error = av;
			return;
		}
		error = '';
		try {
			await onsubmit(av);
		} catch (err) {
			error = errorMessage(err);
		}
	}
</script>

<form
	onsubmit={submit}
	novalidate
	class="flex flex-col gap-4 px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]"
>
	<InputField
		label="Title (optional)"
		bold
		id="availability-title"
		bind:value={title}
		placeholder={DEFAULT_TITLE}
		maxlength={140}
	/>

	{#if !lockKind}
		<Tabs
			id="availability-kind"
			label="What people pick"
			tabs={[
				{ id: 'days', label: 'Whole days' },
				{ id: 'times', label: 'Times' }
			]}
			bind:selected={() => kind, (v) => (kind = v as 'days' | 'times')}
		/>
	{/if}

	<div
		id="availability-kind-panel-{kind}"
		role={lockKind ? undefined : 'tabpanel'}
		aria-labelledby={lockKind ? undefined : `availability-kind-tab-${kind}`}
		class="flex flex-col gap-4"
	>
		<p class="text-body-sm text-secondary">
			{kind === 'days'
				? 'People tick the days they can make.'
				: 'People mark the times they can make on each day.'}
		</p>
		<div class="flex flex-wrap gap-4">
			<InputField
				label="First day"
				type="date"
				bind:value={from}
				oninput={onRangeInput}
				class="min-w-36 flex-1"
			/>
			<InputField
				label="Last day"
				type="date"
				bind:value={to}
				oninput={onRangeInput}
				class="min-w-36 flex-1"
			/>
		</div>
		{#if dates.length > 1}
			<fieldset class="flex flex-col gap-2">
				<legend class="mb-2 text-label">
					Days ({chosen.length}{chosen.length > MAX_DAYS ? `, at most ${MAX_DAYS}` : ''})
				</legend>
				<div class="flex flex-wrap gap-2">
					{#each dates as date (date)}
						{@const on = !skipped.includes(date)}
						<button
							type="button"
							aria-pressed={on}
							onclick={() => toggle(date)}
							class={'rounded-full border px-3 py-1 text-label-sm ' +
								(on
									? 'border-accent-primary bg-accent-primary text-on-accent'
									: 'border-default bg-surface text-secondary line-through')}
						>
							{formatDay(localDate(date))}
						</button>
					{/each}
				</div>
				<span class="text-body-sm text-secondary">Tap a day to leave it out.</span>
			</fieldset>
		{/if}
		{#if kind === 'times'}
			<div class="flex flex-wrap gap-4">
				<SelectField
					label="From"
					options={fromHours}
					bind:value={fromTime}
					onchange={() => (error = '')}
					class="min-w-28 flex-1"
				/>
				<SelectField
					label="To"
					options={toHours}
					bind:value={toTime}
					onchange={() => (error = '')}
					class="min-w-28 flex-1"
				/>
			</div>
		{/if}
	</div>

	<ErrorMessage message={error} />
	<div class="flex justify-end gap-2">
		<Button variant="secondary" name="Cancel" onClick={oncancel} disabled={busy} />
		<Button type="submit" name={submitName} disabled={busy} />
	</div>
</form>
