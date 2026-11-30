<script lang="ts">
  import { onMount } from "svelte";
  import { LESSONS } from "../curriculum/lessons.ts";
  import type { ExerciseResult } from "../../../bindings/machina/models.ts";

  let schemaVersion = $state("loading…");
  let backendAvailable = $state<boolean | null>(null);
  let results = $state<ExerciseResult[]>([]);
  let resultsLoaded = $state(false);

  function lessonTitle(id: string): string {
    return LESSONS.find((l) => l.id === id)?.title ?? id;
  }

  function formatDate(ms: number): string {
    return new Date(ms).toLocaleString();
  }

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
      resultsLoaded = true;
      return;
    }

    backendAvailable = true;
    try {
      schemaVersion = await AppService.SchemaVersion();
    } catch (err) {
      schemaVersion = `error: ${String(err)}`;
    }
    try {
      results = (await AppService.RecentResults(20)) ?? [];
    } catch {
      results = [];
    }
    resultsLoaded = true;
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
    {#if !resultsLoaded}
      <p class="text-base-content/60">Loading…</p>
    {:else if results.length === 0}
      <p class="text-base-content/60">No exercises completed yet.</p>
    {:else}
      <table class="table table-sm">
        <thead>
          <tr>
            <th>Date</th>
            <th>Lesson</th>
            <th class="text-right">WPM</th>
            <th class="text-right">Accuracy</th>
          </tr>
        </thead>
        <tbody>
          {#each results as r (r.id)}
            <tr>
              <td class="text-xs">{formatDate(r.completedAt)}</td>
              <td class="max-w-40 truncate">{lessonTitle(r.lessonId)}</td>
              <td class="text-right">{r.wpm}</td>
              <td class="text-right">{r.accuracyPct}%</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</div>
