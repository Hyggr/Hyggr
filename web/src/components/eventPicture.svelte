<script lang="ts">
	import { pictureUrl, setPicture, type ReportErrors } from '../lib/eventRoom.svelte.ts';

	let {
		roomId,
		mxc,
		canChange = false,
		reportErrors,
		size = 'large'
	}: {
		roomId?: string;
		/** The room avatar as an mxc:// URL, or null when the event has no picture. */
		mxc: string | null;
		/** Organisers get a button to add or change it. */
		canChange: boolean;
		reportErrors: ReportErrors;
		size?: Size;
	} = $props();
	type Size = 'small' | 'large';
	const sizeClass: Record<Size, string> = {
		small: 'w-32 rounded-md',
		large: 'w-full rounded-t-md'
	};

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

<div class="relative shrink-0">
	{#if picture}
		<img src={picture} alt="" class={'h-32 rounded-t-md object-cover ' + sizeClass[size]} />
	{:else}
		<div class="h-16 w-full rounded-t-md bg-subtle"></div>
	{/if}
	{#if canChange && roomId}
		<label
			class="absolute right-2 bottom-2 cursor-pointer rounded-md border border-default bg-surface/90 px-3 py-1 text-label-sm focus-within:outline-2 focus-within:outline-accent-primary"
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
