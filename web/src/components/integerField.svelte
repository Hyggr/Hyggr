<script lang="ts">
	import Minus from '@iconify-svelte/akar-icons/minus';
	import Plus from '@iconify-svelte/akar-icons/plus';

	/**
	 * A whole number of at least 1, typed or stepped with − and +. Only digits
	 * can be typed. Empty means none, e.g. no limit: − from 1 empties it.
	 */
	let {
		label,
		value = $bindable(''),
		placeholder,
		hint,
		disabled = false,
		max = 9999
	}: {
		label: string;
		/** The number as digits, or '' for none. */
		value?: string;
		/** Shown while it's empty. */
		placeholder?: string;
		/** Small text under the field. */
		hint?: string;
		disabled?: boolean;
		max?: number;
	} = $props();

	const uid = $props.id();
	const n = $derived(value ? Number(value) : 0);

	function set(next: number) {
		value = next < 1 ? '' : String(Math.min(next, max));
	}

	// Drops anything but digits, and leading zeros, as you type or paste.
	function clean(e: Event & { currentTarget: HTMLInputElement }) {
		const digits = e.currentTarget.value.replace(/\D/g, '').replace(/^0+/, '');
		value = digits ? String(Math.min(Number(digits), max)) : '';
		e.currentTarget.value = value;
	}

	const stepClass =
		'flex h-11 w-11 shrink-0 items-center justify-center rounded-md border border-default bg-subtle text-accent-primary transition-colors hover:bg-surface disabled:opacity-60';
</script>

<div class="flex flex-col gap-2">
	<label for="{uid}-input" class="text-body">{label}</label>
	<div class="flex items-center gap-2">
		<button
			type="button"
			aria-label="Decrease {label.toLowerCase()}"
			disabled={disabled || !value}
			onclick={() => set(n - 1)}
			class={stepClass}
		>
			<Minus class="h-5 w-5" aria-hidden="true" />
		</button>
		<input
			id="{uid}-input"
			type="text"
			inputmode="numeric"
			pattern="[0-9]*"
			autocomplete="off"
			{value}
			{placeholder}
			{disabled}
			oninput={clean}
			onkeydown={(e) => {
				if (e.key === 'ArrowUp') set(n + 1);
				else if (e.key === 'ArrowDown') set(n - 1);
				else return;
				e.preventDefault();
			}}
			class="h-11 min-w-0 flex-1 rounded-md border border-default bg-subtle px-3 text-center text-body placeholder:text-secondary placeholder:italic focus:outline-2 focus:outline-accent-primary disabled:opacity-60"
		/>
		<button
			type="button"
			aria-label="Increase {label.toLowerCase()}"
			disabled={disabled || n >= max}
			onclick={() => set(n + 1)}
			class={stepClass}
		>
			<Plus class="h-5 w-5" aria-hidden="true" />
		</button>
	</div>
	{#if hint}
		<span class="text-body-sm text-secondary">{hint}</span>
	{/if}
</div>
