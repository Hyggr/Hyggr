<script lang="ts">
  import { onMount } from "svelte";
  import { api, type InstanceConfig } from "../lib/api.ts";

  // $state makes these reactive: the page updates when they change.
  let config = $state<InstanceConfig | null>(null);
  let error = $state("");

  onMount(async () => {
    try {
      config = await api.config();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  });
</script>

<h1>Hyggr</h1>

{#if config}
  <p>Connected to the server for <strong>{config.serverName}</strong>.</p>
{:else if error}
  <p class="error">Can't reach the server: {error}</p>
{:else}
  <p>Connecting…</p>
{/if}

<style>
  .error {
    color: crimson;
  }
</style>
