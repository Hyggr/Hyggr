<script lang="ts">
	import Cross from '@iconify-svelte/akar-icons/cross';
	import ImageIcon from '@iconify-svelte/akar-icons/image';
	import { DEFAULT_ICON, EVENT_ICONS } from '../lib/eventIcons.ts';

	/**
	 * The event's picture: either one of your own or one of the predefined icons,
	 * never both. A box above the icons uploads a picture and then shows it;
	 * picking an icon drops it. Without onPicture there's no box, only the icons.
	 */
	let {
		value = $bindable(DEFAULT_ICON),
		picture = null,
		onPicture,
		onRemovePicture,
		disabled = false,
		label = 'Picture'
	}: {
		/** The chosen icon's key. Kept while a picture is chosen, which then shows instead. */
		value?: string;
		/** The chosen picture's URL, or null when an icon is chosen. */
		picture?: string | null;
		/** Called with the file you chose to upload. */
		onPicture?: (file: File) => void;
		/** Called when you remove the picture, or pick an icon while a picture is chosen. */
		onRemovePicture?: () => void;
		disabled?: boolean;
		label?: string;
	} = $props();

	const uid = $props.id();

	function chose(e: Event & { currentTarget: HTMLInputElement }) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (file) onPicture?.(file);
	}
</script>

<div role="group" aria-labelledby="{uid}-label" class="flex flex-col gap-2">
	<span id="{uid}-label" class="text-body">{label}</span>
	{#if onPicture}
		{#if picture}
			<div class="relative">
				<img src={picture} alt="" class="h-40 w-full rounded-md object-cover" />
				<div class="absolute right-2 bottom-2 flex gap-2">
					<label
						class={[
							'rounded-md border border-default bg-surface/90 px-3 py-1 text-label-sm focus-within:outline-2 focus-within:outline-accent-primary',
							disabled ? 'opacity-60' : 'cursor-pointer'
						]}
					>
						Change
						<input type="file" accept="image/*" {disabled} onchange={chose} class="sr-only" />
					</label>
					<button
						type="button"
						aria-label="Remove picture"
						{disabled}
						onclick={() => onRemovePicture?.()}
						class="flex items-center rounded-md border border-default bg-surface/90 px-2 py-1 disabled:opacity-60"
					>
						<Cross class="h-4 w-4" aria-hidden="true" />
					</button>
				</div>
			</div>
		{:else}
			<label
				class={[
					'flex flex-col items-center gap-1 rounded-md border-2 border-dashed border-default px-4 py-5 text-center transition-colors focus-within:outline-2 focus-within:outline-accent-primary',
					disabled ? 'opacity-60' : 'cursor-pointer hover:bg-subtle'
				]}
			>
				<span class="flex items-center gap-2 text-label text-accent-primary">
					<ImageIcon class="h-6 w-6" aria-hidden="true" />
					Upload your own picture
				</span>
				<span class="text-body-sm text-secondary">Any image, up to 10 MB</span>
				<input type="file" accept="image/*" {disabled} onchange={chose} class="sr-only" />
			</label>
		{/if}
		<div class="flex items-center gap-3 text-body-sm text-secondary">
			<span class="h-px flex-1 bg-default"></span>
			or pick an icon
			<span class="h-px flex-1 bg-default"></span>
		</div>
	{:else}
		<span class="-mt-1 text-body-sm text-secondary">Shown when there's no picture</span>
	{/if}
	<div class="flex flex-wrap gap-2">
		{#each Object.entries(EVENT_ICONS) as [key, { label: name, icon: Icon }] (key)}
			{@const chosen = !picture && value === key}
			<button
				type="button"
				aria-label={name}
				aria-pressed={chosen}
				{disabled}
				onclick={() => {
					if (picture) onRemovePicture?.();
					value = key;
				}}
				class={[
					'flex h-11 w-11 items-center justify-center rounded-md border transition-colors disabled:opacity-60',
					chosen
						? 'border-accent-primary bg-accent-primary text-on-accent'
						: 'border-default bg-subtle text-accent-primary hover:bg-surface'
				]}
			>
				<Icon class="h-6 w-6" aria-hidden="true" />
			</button>
		{/each}
	</div>
</div>
