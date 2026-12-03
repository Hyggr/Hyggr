<script lang="ts">
	import { eventIcon } from '../lib/eventIcons.ts';
	import { pictureUrl, setPicture, type ReportErrors } from '../lib/eventRoom.svelte.ts';

	let {
		roomId,
		mxc,
		canChange = false,
		reportErrors,
		size = 'large',
		icon
	}: {
		roomId?: string;
		/** The room avatar as an mxc:// URL, or null when the event has no picture. */
		mxc: string | null;
		/** The event's predefined icon (lib/eventIcons.ts), shown while there's no picture. */
		icon?: string | null;
		/** Organisers get a button to add or change it. */
		canChange: boolean;
		reportErrors: ReportErrors;
		size?: Size;
	} = $props();
	/** small: the event card's. square: next to the date and place on the event page. large: a banner. */
	type Size = 'small' | 'square' | 'large';
	const sizeClass: Record<Size, string> = {
		small: 'h-32 w-32 rounded-md',
		square: 'h-16 w-16 rounded-md',
		large: 'h-32 w-full rounded-t-md'
	};
	// The grey stand-in while there's no picture. The banner's is lower.
	const emptyClass: Record<Size, string> = { ...sizeClass, large: 'h-16 w-full rounded-t-md' };
	const iconClass: Record<Size, string> = {
		small: 'h-14 w-14',
		square: 'h-8 w-8',
		large: 'h-10 w-10'
	};
	const Icon = $derived(eventIcon(icon)?.icon);

	// Loaded with the access token (see pictureUrl).
	let picture = $state<string | null>(null);
	$effect(() => {
		picture = null;
		if (!mxc) return;
		let current = true;
		pictureUrl(mxc, 800, 400)
			.then((url) => current && (picture = url))
			.catch(() => {});
		return () => (current = false);
	});

	let input = $state<HTMLInputElement>();
	let uploading = $state(false);
	async function change() {
		const file = input?.files?.[0];
		if (!file) return;
		if (!roomId) return;
		uploading = true;
		await reportErrors(() => setPicture(roomId, file));
		uploading = false;
		input!.value = '';
	}
</script>

<!-- On the banner the button sits on the picture; a square has no room, so it goes below. -->
<div class={'shrink-0 ' + (size === 'large' ? 'relative' : 'flex flex-col items-center gap-2')}>
	{#if picture}
		<img src={picture} alt="" class={'object-cover ' + sizeClass[size]} />
	{:else if Icon}
		<div
			class={'flex items-center justify-center bg-subtle text-accent-primary ' + emptyClass[size]}
		>
			<Icon class={iconClass[size]} aria-hidden="true" />
		</div>
	{:else}
		<div class={'bg-subtle ' + emptyClass[size]}></div>
	{/if}
	{#if canChange && roomId}
		<label
			class:absolute={size === 'large'}
			class:right-2={size === 'large'}
			class:bottom-2={size === 'large'}
			class="cursor-pointer rounded-md border border-default bg-surface/90 px-3 py-1 text-label-sm focus-within:outline-2 focus-within:outline-accent-primary"
		>
			{picture ? 'Change picture' : 'Add a picture'}
			<input
				bind:this={input}
				type="file"
				accept="image/*"
				disabled={uploading}
				onchange={change}
				class="sr-only"
			/>
		</label>
	{/if}
</div>
