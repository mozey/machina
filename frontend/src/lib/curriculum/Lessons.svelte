<script lang="ts">
  import { onMount } from "svelte";
  import { LESSONS } from "./lessons.ts";
  import type { LessonBest } from "../../../bindings/machina/models.ts";

  let {
    onSelectLesson,
    onClose,
  }: {
    onSelectLesson: (id: string) => void;
    onClose: () => void;
  } = $props();

  // The Wails binding, loaded lazily so the list still renders in a plain
  // browser (backend null: the best-result column is omitted).
  let backend: typeof import("../../../bindings/machina") | null = $state(null);
  let bests = $state<LessonBest[]>([]);
  let loaded = $state(false);

  onMount(async () => {
    try {
      backend = await import("../../../bindings/machina");
    } catch {
      backend = null;
      loaded = true;
      return;
    }
    try {
      bests = (await backend.AppService.BestResults()) ?? [];
    } catch {
      bests = [];
    }
    loaded = true;
  });

  // Close the list with Escape. The exercise is not mounted on this page, so
  // its global keydown listener cannot interfere.
  $effect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  });

  function bestFor(id: string): LessonBest | null {
    return bests.find((b) => b.lessonId === id) ?? null;
  }
</script>

<div class="card flex-1 min-h-0 w-full max-w-3xl overflow-hidden bg-base-100 shadow-xl">
  <div class="card-body items-center gap-2 p-4">
    <div class="flex w-full items-center justify-between">
      <h2 class="card-title">Lessons</h2>
      <button class="btn btn-ghost btn-sm" aria-label="Close lessons" onclick={onClose}>
        ✕
      </button>
    </div>

    <ul class="w-full menu rounded-box bg-base-200/50 p-1">
      {#each LESSONS as lesson (lesson.id)}
        <li>
          <button class="flex items-center justify-between" onclick={() => onSelectLesson(lesson.id)}>
            <span class="truncate">{lesson.title}</span>
            <span class="flex shrink-0 items-center gap-2">
              <span class="badge badge-ghost badge-sm">{lesson.category}</span>
              {#if loaded && backend}
                {@const best = bestFor(lesson.id)}
                {#if best}
                  <span class="text-xs text-base-content/80">
                    {best.wpm} WPM / {best.accuracyPct}%
                  </span>
                {:else}
                  <span class="text-xs text-base-content/50">not attempted yet</span>
                {/if}
              {/if}
            </span>
          </button>
        </li>
      {/each}
    </ul>
  </div>
</div>
