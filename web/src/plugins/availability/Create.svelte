<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import Button from '../../components/button.svelte';
	import ErrorMessage from '../../components/errorMessage.svelte';
	import InputField from '../../components/inputField.svelte';
	import Tabs from '../../components/tabs.svelte';
	import type { CreateProps } from '../types.ts';
	import {
		buildAvailability,
		datesBetween,
		DEFAULT_TITLE,
		formatDay,
		localDate,
		MAX_DAYS,
		postAvailability
	} from './availability.ts';
	import { toDateField } from '../../lib/format.ts';

	/**
	 * The sheet for asking when people are free: whole days, or times on some
	 * days. You pick the first and last day, then can leave out days in between.
	 */
	let { roomId, onSend }: CreateProps = $props();

	// A modal <dialog> styled as a sheet from the bottom, like the wheel's.
	let sheet = $state<HTMLDialogElement>();
	let title = $state('');
	let kind = $state<'days' | 'times'>('days');
	let from = $state('');
	let to = $state('');
	let skipped = $state<string[]>([]);
	// The rest are set by open(), each time the sheet opens.
	let fromTime = $state('');
	let toTime = $state('');
	let error = $state('');
	let sending = $state(false);

	const range = $derived(datesBetween(from, to));
	const dates = $derived(typeof range === 'string' ? [] : range);
	const chosen = $derived(dates.filter((d) => !skipped.includes(d)));

	/** Opens the sheet with the coming week picked. */
	export function open() {
		const today = new Date();
		const inAWeek = new Date(today);
		inAWeek.setDate(today.getDate() + 6);
		title = '';
		kind = 'days';
		from = toDateField(today);
		to = toDateField(inAWeek);
		skipped = [];
		fromTime = '17:00';
		toTime = '22:00';
		error = '';
		sheet?.showModal();
	}

	function close() {
		sheet?.close();
	}

	// Tapping the dimmed backdrop: the click lands on the <dialog> itself.
	function onSheetClick(e: MouseEvent) {
		if (e.target === sheet) close();
	}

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
		if (sending) return;
		if (typeof range === 'string') {
			error = range;
			return;
		}
		const av = buildAvailability({ title, kind, dates: chosen, fromTime, toTime });
		if (typeof av === 'string') {
			error = av;
			return;
		}
		sending = true;
		error = '';
		try {
			onSend();
			await postAvailability(roomId, av);
			close();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			sending = false;
		}
	}
</script>

<dialog
	bind:this={sheet}
	onclick={onSheetClick}
	aria-labelledby="create-availability-title"
	class="mx-auto mt-auto mb-0 max-h-[90dvh] w-full max-w-lg rounded-t-md border border-b-0 border-default bg-surface p-0 text-primary shadow-lg transition-transform duration-200 backdrop:bg-scrim/40 open:flex open:flex-col starting:open:translate-y-full"
>
	<header class="flex items-center gap-3 border-b border-default px-4 py-3">
		<h2 id="create-availability-title" class="flex-1 text-h3">When are you free?</h2>
		<Button variant="icon" ariaLabel="Close" onClick={close}>
			<Cross class="h-5 w-5" aria-hidden="true" />
		</Button>
	</header>
	<form
		onsubmit={submit}
		novalidate
		class="flex flex-col gap-4 overflow-y-auto px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]"
	>
		<InputField
			label="Title (optional)"
			bold
			id="availability-title"
			bind:value={title}
			placeholder={DEFAULT_TITLE}
			maxlength={140}
		/>

		<Tabs
			id="availability-kind"
			label="What people pick"
			tabs={[
				{ id: 'days', label: 'Whole days' },
				{ id: 'times', label: 'Times' }
			]}
			bind:selected={() => kind, (v) => (kind = v as 'days' | 'times')}
		/>

		<div
			id="availability-kind-panel-{kind}"
			role="tabpanel"
			aria-labelledby="availability-kind-tab-{kind}"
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
					<InputField
						label="From"
						type="time"
						step={1800}
						bind:value={fromTime}
						oninput={() => (error = '')}
						class="min-w-28 flex-1"
					/>
					<InputField
						label="To"
						type="time"
						step={1800}
						bind:value={toTime}
						oninput={() => (error = '')}
						class="min-w-28 flex-1"
					/>
				</div>
			{/if}
		</div>

		<ErrorMessage message={error} />
		<div class="flex justify-end gap-2">
			<Button variant="secondary" name="Cancel" onClick={close} />
			<Button type="submit" name="Ask" disabled={sending} />
		</div>
	</form>
</dialog>
