<script lang="ts">
	import Button from './button.svelte';

	type Step = 'needed' | 'incoming' | 'waiting' | 'emoji' | 'done' | 'cancelled';

	let {
		step,
		emoji = [],
		onStart,
		onRecover,
		onAccept,
		onConfirm,
		onReject,
		onCancel,
		onClose
	}: {
		/** "needed": this device isn't verified yet. The rest follow the verification. */
		step: Step;
		/** The 7 emojis to compare, as [emoji, name]. */
		emoji?: [string, string][];
		/** "Verify" on "needed". Without it (no other device), the button isn't shown. */
		onStart?: () => void;
		/** "Use recovery key" on "needed". Without it (no recovery key), the button isn't shown. */
		onRecover?: () => void;
		onAccept?: () => void;
		onConfirm?: () => void;
		onReject?: () => void;
		onCancel?: () => void;
		onClose?: () => void;
	} = $props();
</script>

<section
	aria-live="polite"
	class="@container flex flex-col gap-3 rounded-md border border-default bg-surface p-4 text-primary"
>
	{#if step === 'needed'}
		<h2 class="text-h3">Verify this device</h2>
		<p class="text-body-sm text-secondary">
			To read encrypted messages from before you signed in here,
			{#if onStart && onRecover}
				approve this device from another phone or computer where you use Hyggr, or enter your
				recovery key.
			{:else if onStart}
				approve this device from another phone or computer where you use Hyggr.
			{:else}
				enter your recovery key.
			{/if}
		</p>
		<div class="flex flex-wrap items-center gap-2">
			{#if onStart}
				<Button name="Verify" onClick={onStart} />
			{/if}
			{#if onRecover}
				<Button
					name="Use recovery key"
					variant={onStart ? 'secondary' : 'primary'}
					onClick={onRecover}
				/>
			{/if}
		</div>
	{:else if step === 'incoming'}
		<h2 class="text-h3">New sign-in</h2>
		<p class="text-body-sm text-secondary">
			Did you just sign in on another device? Approving it lets it read your encrypted messages.
		</p>
		<div class="flex gap-2">
			<Button name="Approve" onClick={onAccept} />
			<Button name="Not me" variant="secondary" onClick={onCancel} />
		</div>
	{:else if step === 'waiting'}
		<h2 class="text-h3">Waiting for your other device…</h2>
		<Button name="Cancel" variant="mutedLink" class="self-start" onClick={onCancel} />
	{:else if step === 'emoji'}
		<h2 class="text-h3">Compare the emojis</h2>
		<p class="text-body-sm text-secondary">
			Check that your other device shows the same emojis, in the same order.
		</p>
		<ol class="grid grid-cols-4 gap-2 @lg:grid-cols-7">
			<!-- Not keyed: the same emoji can come up twice, and the list never reorders. -->
			{#each emoji as [symbol, name]}
				<li class="flex flex-col items-center gap-1">
					<span class="text-h1" aria-hidden="true">{symbol}</span>
					<span class="text-body-sm text-secondary">{name}</span>
				</li>
			{/each}
		</ol>
		<!-- On a narrow screen the second button goes on its own line instead of its text wrapping. -->
		<div class="flex flex-wrap gap-2">
			<Button name="They match" class="whitespace-nowrap" onClick={onConfirm} />
			<Button
				name="They don't match"
				variant="secondary"
				class="whitespace-nowrap"
				onClick={onReject}
			/>
		</div>
	{:else if step === 'done'}
		<h2 class="text-h3">Device verified</h2>
		<p class="text-body-sm text-secondary">
			Earlier messages show up on the new device in a moment.
		</p>
		<Button name="Close" variant="secondary" class="self-start" onClick={onClose} />
	{:else if step === 'cancelled'}
		<h2 class="text-h3">Verification stopped</h2>
		<p class="text-body-sm text-secondary">Nothing was changed. You can try again.</p>
		<Button name="Close" variant="secondary" class="self-start" onClick={onClose} />
	{/if}
</section>
