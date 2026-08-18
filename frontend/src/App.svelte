<script lang="ts">
  import { onMount } from "svelte";
  import { System } from "@wailsio/runtime";
  import Exercise from "./lib/exercise/Exercise.svelte";
  import Keyboard from "./lib/keyboard/Keyboard.svelte";

  let schemaVersion = $state("loading…");
  let backendAvailable = $state<boolean | null>(null);
  let isMac = $state(false);

  onMount(async () => {
    // Detect macOS via the Wails runtime. The traffic-light buttons overlap the
    // webview only on macOS's hidden inset title bar (main.go
    // MacTitleBarHiddenInset); other platforms use the standard OS frame. The
    // async Environment() call is reliable here, unlike the synchronous
    // System.IsMac(), which reads window._wails.environment before it may be
    // populated. In browser mode the call fails, so fall back to navigator.
    try {
      const env = await System.Environment();
      isMac = env.OS === "darwin";
    } catch {
      isMac = typeof navigator !== "undefined" && /Mac/.test(navigator.platform);
    }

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

<main class="flex min-h-screen flex-col bg-base-300 p-8">
  {#if isMac}
    <div class="h-[50px] [--wails-draggable:drag]" aria-hidden="true"></div>
  {/if}

  <div class="flex flex-1 flex-col items-center justify-center gap-8">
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
  </div>
</main>
