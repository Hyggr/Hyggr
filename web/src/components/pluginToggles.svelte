<script lang="ts">
	import type { Plugin } from '../plugins/types.ts';
	import Checkbox from './checkbox.svelte';

	/** Lets organisers turn the event's plugins on and off. */
	let {
		plugins,
		enabled,
		onChange,
		disabled = false
	}: {
		/** The plugins to offer: the ones this instance has. */
		plugins: Plugin[];
		/** IDs turned on now. May include plugins not offered here; they're kept. */
		enabled: string[];
		/** Called with the new list of IDs. */
		onChange: (enabled: string[]) => void;
		disabled?: boolean;
	} = $props();

	function toggle(id: string, on: boolean) {
		onChange(on ? [...enabled.filter((e) => e !== id), id] : enabled.filter((e) => e !== id));
	}
</script>

<fieldset class="flex flex-col gap-3">
	<legend class="mb-2 text-label">Features</legend>
	{#each plugins as plugin (plugin.id)}
		<Checkbox
			label={plugin.name}
			hint={plugin.description}
			checked={enabled.includes(plugin.id)}
			{disabled}
			onchange={(e) => toggle(plugin.id, e.currentTarget.checked)}
		/>
	{/each}
</fieldset>
