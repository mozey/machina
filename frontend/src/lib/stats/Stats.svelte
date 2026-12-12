<script lang="ts">
  import { onMount } from "svelte";
  import type { Lesson } from "../exercise/lesson.ts";
  import type { ExerciseResult } from "../../../bindings/machina/models.ts";
  import ProgressChart from "./ProgressChart.svelte";

  let {
    onClose,
    lessons = [],
  }: {
    onClose: () => void;
    // The full merged catalog (custom lessons + built-ins), so custom lesson
    // titles resolve instead of falling back to raw ids.
    lessons: Lesson[];
  } = $props();

  let results = $state<ExerciseResult[]>([]);
  let resultsLoaded = $state(false);
  // Lesson filter for the graph: "all" or a lesson id present in the results.
  let lessonFilter = $state("all");
  // The Wails binding, loaded lazily so the page still renders in a plain
  // browser (null: the clear-history button is omitted — nothing to clear).
  let backend: typeof import("../../../bindings/machina") | null = $state(null);
  // Clear is a two-step in-button confirmation: window.confirm() is not
  // implemented by WKWebView without a UI delegate (it returns false
  // silently), so a native dialog cannot be relied on.
  let confirmingClear = $state(false);
  let confirmTimer: ReturnType<typeof setTimeout> | undefined;

  function lessonTitle(id: string): string {
    return lessons.find((l) => l.id === id)?.title ?? id;
  }

  function formatDate(ms: number): string {
    const d = new Date(ms);
    const pad = (n: number) => String(n).padStart(2, "0");
    return (
      `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` +
      ` ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    );
  }

  // Chronological order for the graph (the binding returns most-recent first).
  const filteredResults = $derived(
    results
      .filter((r) => lessonFilter === "all" || r.lessonId === lessonFilter)
      .slice()
      .reverse(),
  );

  // Distinct lessons that have at least one recorded result, ordered as in the
  // lessons list (custom lessons first, then the built-in teaching order).
  // Lessons missing from the list (e.g. a deleted custom lesson) go last.
  const resultLessons = $derived.by(() => {
    const seen: string[] = [];
    for (const r of results) {
      if (!seen.includes(r.lessonId)) seen.push(r.lessonId);
    }
    const pos = (id: string) => {
      const i = lessons.findIndex((l) => l.id === id);
      return i === -1 ? lessons.length : i;
    };
    return seen.sort((a, b) => pos(a) - pos(b));
  });

  // Disarm the confirmation prompt if the user doesn't follow through.
  function disarmClear() {
    confirmingClear = false;
    clearTimeout(confirmTimer);
  }

  async function clearHistory() {
    if (!backend) return;
    if (!confirmingClear) {
      confirmingClear = true;
      // Auto-disarm so the armed state never lingers unnoticed.
      confirmTimer = setTimeout(() => (confirmingClear = false), 4000);
      return;
    }
    disarmClear();
    try {
      await backend.AppService.ClearResults();
    } catch {
      return;
    }
    results = [];
    lessonFilter = "all";
  }

  onMount(async () => {
    try {
      // Load the Wails binding lazily so the rest of the UI (e.g. the
      // keyboard) still renders in a plain browser, where the Wails runtime
      // isn't available.
      backend = await import("../../../bindings/machina");
    } catch {
      // In browser mode the binding's `/wails/runtime.js` import can't resolve.
      resultsLoaded = true;
      return;
    }

    try {
      results = (await backend.AppService.RecentResults(200)) ?? [];
    } catch {
      results = [];
    }
    resultsLoaded = true;
  });
</script>

<div class="flex h-full w-full max-w-3xl flex-col gap-3">
  <div class="card w-full shrink-0 bg-base-100 shadow-xl">
    <div class="card-body gap-3 p-4">
      <div class="flex w-full items-center justify-between">
        <h2 class="card-title">Progress</h2>
        <div class="flex items-center gap-1">
          <select class="select select-sm" bind:value={lessonFilter} aria-label="Filter by lesson">
            <option value="all">All lessons</option>
            {#each resultLessons as id (id)}
              <option value={id}>{lessonTitle(id)}</option>
            {/each}
          </select>
          <button class="btn btn-ghost btn-sm" aria-label="Close stats" onclick={onClose}>
            ✕
          </button>
        </div>
      </div>

      {#if !resultsLoaded}
        <p class="text-base-content/60">Loading…</p>
      {:else if results.length === 0}
        <p class="text-base-content/60">No exercises completed yet.</p>
      {:else if filteredResults.length === 0}
        <p class="text-base-content/60">No results for this lesson yet.</p>
      {:else}
        <ProgressChart results={filteredResults} lessonTitle={lessonTitle} />
      {/if}
    </div>
  </div>

  <!-- flex-1 + min-h-0: the table scrolls inside this card so the whole
       stats column always fits the fixed 1100×780 window without clipping
       the graph card above it. -->
  <div class="card w-full flex-1 min-h-0 bg-base-100 shadow-xl">
    <div class="card-body w-full flex-1 min-h-0 gap-2 p-4">
      <div class="flex w-full shrink-0 items-center justify-between">
        <h2 class="card-title">Exercise history</h2>
        {#if backend && resultsLoaded && results.length > 0}
          {#if confirmingClear}
            <button class="btn btn-error btn-sm" onclick={clearHistory} onblur={disarmClear}>
              Clear all history?
            </button>
          {:else}
            <button class="btn btn-ghost btn-sm" onclick={clearHistory}>Clear history</button>
          {/if}
        {/if}
      </div>
      {#if !resultsLoaded}
        <p class="shrink-0 text-base-content/60">Loading…</p>
      {:else if results.length === 0}
        <p class="shrink-0 text-base-content/60">No exercises completed yet.</p>
      {:else}
        <div class="min-h-0 flex-1 overflow-y-auto">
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
              {#each results.slice(0, 20) as r (r.id)}
                <tr>
                  <td class="text-xs">{formatDate(r.completedAt)}</td>
                  <td class="max-w-40 truncate">{lessonTitle(r.lessonId)}</td>
                  <td class="text-right">{r.wpm}</td>
                  <td class="text-right">{r.accuracyPct}%</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>
  </div>
</div>
