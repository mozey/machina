<script lang="ts">
  import { onMount } from "svelte";
  import Exercise from "./lib/exercise/Exercise.svelte";
  import Keyboard from "./lib/keyboard/Keyboard.svelte";

  let schemaVersion = $state("loading…");
  let backendAvailable = $state<boolean | null>(null);

  onMount(async () => {
    let AppService;
    try {
      // Load the Wails binding lazily so the rest of the UI (e.g. the
      // keyboard) still renders in a plain browser, where the Wails runtime
      // isn't available.
      ({ AppService } = await import("../bindings/machina"));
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

<main class="flex min-h-screen flex-col items-center justify-center gap-8 bg-base-300 p-8">
  <h1 class="text-4xl font-bold">machina</h1>

  <div class="card w-96 bg-base-100 shadow-xl">
    <div class="card-body items-center text-center">
      <h2 class="card-title">Backend</h2>
      <p>SQLite schema version:</p>
      {#if backendAvailable === false}
        <p class="badge badge-outline badge-lg">browser mode (backend not available)</p>
      {:else}
        <p class="badge badge-primary badge-lg">{schemaVersion}</p>
      {/if}
      <div class="card-actions">
        <button class="btn btn-primary">btn-primary</button>
      </div>
    </div>
  </div>

  <Exercise />

  <Keyboard />
</main>
