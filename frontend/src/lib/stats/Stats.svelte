<script lang="ts">
  import { onMount } from "svelte";

  let schemaVersion = $state("loading…");
  let backendAvailable = $state<boolean | null>(null);

  onMount(async () => {
    let AppService;
    try {
      // Load the Wails binding lazily so the rest of the UI (e.g. the
      // keyboard) still renders in a plain browser, where the Wails runtime
      // isn't available.
      ({ AppService } = await import("../../../bindings/machina"));
    } catch {
      // In browser mode the binding's `/wails/runtime.js` import can't resolve.
      backendAvailable = false;
      return;
    }

    backendAvailable = true;
    try {
      schemaVersion = await AppService.SchemaVersion();
    } catch (err) {
      schemaVersion = `error: ${String(err)}`;
    }
  });
</script>

<div class="card w-96 bg-base-100 shadow-xl">
  <div class="card-body items-center text-center">
    <h2 class="card-title">Backend</h2>
    <p>SQLite schema version:</p>
    {#if backendAvailable === false}
      <p class="badge badge-outline badge-lg">browser mode (backend not available)</p>
    {:else}
      <p class="badge badge-primary badge-lg">{schemaVersion}</p>
    {/if}
  </div>
</div>

<div class="card w-96 bg-base-100 shadow-xl">
  <div class="card-body items-center text-center">
    <h2 class="card-title">Exercise history</h2>
    <!-- Stub only: real exercise results/history persistence is designed in
         spec/done/2026-08-15-typing-exercises.md ("Persistence" and "Additional
         metrics"), but is intentionally not implemented here. -->
    <p class="text-base-content/60">No exercises completed yet.</p>
  </div>
</div>
