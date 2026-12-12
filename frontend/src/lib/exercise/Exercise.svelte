<script lang="ts">
  import { onMount } from "svelte";
  import { createExercise, type ExerciseSnapshot } from "./engine.ts";
  import {
    serializeExerciseState,
    type PersistedExerciseState,
  } from "./persist.ts";
  import { computeMetrics } from "./metrics.ts";
  import { keyEventToAction } from "./input.ts";
  import type { Lesson } from "./lesson.ts";
  import { nextLessonId, prevLessonId } from "../curriculum/lessons.ts";
  import type { LessonBest } from "../../../bindings/machina/models.ts";

  let {
    lesson,
    savedState = null,
    onSelectLesson,
    onOpenLessons,
    onOpenStats,
    onNextCharChange,
  }: {
    lesson: Lesson;
    savedState?: PersistedExerciseState | null;
    onSelectLesson: (id: string) => void;
    onOpenLessons: () => void;
    onOpenStats: () => void;
    onNextCharChange?: (char: string | null) => void;
  } = $props();

  // The Wails binding, loaded lazily so the exercise still works in a plain
  // browser (backend null: no persistence, no personal bests).
  let backend: typeof import("../../../bindings/machina") | null = $state(null);

  let exercise = createExercise(lesson.text);

  // Svelte-reactive mirror of the pure engine. Reassigned after every mutation
  // so the view re-renders; the engine remains the source of truth.
  let snapshot = $state<ExerciseSnapshot>(exercise.snapshot());

  const metrics = $derived(computeMetrics(snapshot));

  // Personal best for the current lesson, and whether the run that just
  // finished set it.
  let best = $state<LessonBest | null>(null);
  let newBest = $state(false);
  // Guards against recording the same finished run twice; re-armed on restart
  // and lesson change.
  let recordedRun = $state(false);

  function refresh() {
    snapshot = exercise.snapshot();
  }

  // The lesson text renders in a fixed 3-line window; keep the current
  // character's line aligned to the top of the window, so the view scrolls
  // line-by-line as soon as the top line has been typed (overflow-hidden is
  // programmatically scrollable).
  let textEl = $state<HTMLDivElement>();

  $effect(() => {
    const el = textEl;
    if (!el) return;
    const span = el.children[snapshot.index] as HTMLElement | undefined;
    // Finished runs have no current character (index === target.length, where
    // children holds only the bottom spacer); keep the view as-is.
    if (!span || snapshot.index >= snapshot.target.length) return;
    const cRect = el.getBoundingClientRect();
    const sRect = span.getBoundingClientRect();
    el.scrollTop += sRect.top - cRect.top;
  });

  function restart() {
    exercise.reset();
    recordedRun = false;
    refresh();
  }

  async function loadBest() {
    if (!backend) return;
    try {
      const bests = (await backend.AppService.BestResults()) ?? [];
      best = bests.find((b) => b.lessonId === lesson.id) ?? null;
    } catch {
      best = null;
    }
  }

  async function recordResult() {
    if (!backend) return;
    const result = {
      id: 0,
      lessonId: lesson.id,
      completedAt: Date.now(),
      accuracyPct: metrics.accuracyPct,
      wpm: metrics.wpm,
      errorCount: metrics.errorCount,
      correctCount: metrics.correctCount,
      totalCount: metrics.totalCount,
      elapsedMs: metrics.elapsedMs,
    };
    try {
      await backend.AppService.RecordResult(result);
    } catch {
      return;
    }
    await loadBest();
    // After the record, `best` includes this run; a tie means this run is the
    // stored best (ties resolve to the latest run).
    newBest = best !== null && metrics.wpm >= best.wpm;
  }

  // Rebuild the engine when the lesson changes so a fresh exercise starts in
  // the ready phase with the new target text, and re-arm per-run state.
  $effect(() => {
    if (lesson.id) {
      exercise = createExercise(lesson.text);
      refresh();
      newBest = false;
      recordedRun = false;
      if (backend) void loadBest();
    }
  });

  // Restore the persisted in-progress run once, when the saved lesson is the
  // one on screen. Declared after the lesson-rebuild effect so the restored
  // engine wins on mount and whenever the savedState prop arrives after the
  // async settings fetch. `consumed` guards against resurrecting cleared or
  // finished state after in-session lesson switches and restarts.
  let consumed = $state(false);

  $effect(() => {
    if (!savedState || consumed || savedState.lessonId !== lesson.id) return;
    exercise = createExercise(lesson.text, Date.now, {
      typed: savedState.typed,
    });
    refresh();
    consumed = true;
  });

  // Persist the run as it changes, debounced so typing bursts cost one write.
  // The cleanup clears the pending timer, so lesson switches and unmounts
  // never write a stale lesson's state. An empty typed array (after Restart)
  // is written too — that is how the saved slot gets cancelled. Fire-and-
  // forget with errors swallowed, matching the app's other binding calls.
  let persistTimer: ReturnType<typeof setTimeout> | undefined;

  $effect(() => {
    const snap = snapshot;
    const lessonId = lesson.id;
    const b = backend;
    if (!b) return;
    clearTimeout(persistTimer);
    persistTimer = setTimeout(() => {
      void b.AppService
        .SetSetting("exercise_state", serializeExerciseState(lessonId, snap.typed))
        .catch(() => {});
    }, 500);
    return () => clearTimeout(persistTimer);
  });

  // Record exactly one result per finished run.
  $effect(() => {
    if (snapshot.phase === "finished" && !recordedRun) {
      recordedRun = true;
      void recordResult();
    }
  });

  // Report the next character to type on every keystroke, restart, and lesson
  // change, so the keyboard can show the finger hint. This includes the ready
  // phase, so the hint for the first character is visible before typing
  // starts; null when finished or out of bounds.
  $effect(() => {
    if (!onNextCharChange) return;
    const char =
      snapshot.phase !== "finished" && snapshot.index < snapshot.target.length
        ? snapshot.target[snapshot.index]
        : null;
    onNextCharChange(char);
  });

  function onKeyDown(event: KeyboardEvent) {
    const action = keyEventToAction(event.key, event.repeat, {
      ctrl: event.ctrlKey,
      meta: event.metaKey,
      alt: event.altKey,
    }, {
      // Multi-line lessons (custom ones and the built-in scales) type their
      // paragraph breaks with Enter; the other built-in lessons are
      // single-line, so Enter stays a no-op.
      allowNewline: lesson.text.includes("\n"),
    });

    if (action.type === "insert") {
      exercise.insert(action.char);
      event.preventDefault();
      refresh();
    } else if (action.type === "backspace") {
      exercise.backspace();
      event.preventDefault();
      refresh();
    }
  }

  $effect(() => {
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  });

  onMount(async () => {
    try {
      backend = await import("../../../bindings/machina");
    } catch {
      backend = null;
    }
  });
</script>

<div class="card relative flex-1 min-h-0 w-full max-w-3xl overflow-hidden bg-base-100 shadow-xl">
  <div class="card-body items-center text-center gap-3 p-4">
    <div class="flex w-full items-center gap-2">
      <div class="flex gap-1">
        <button
          class="btn btn-ghost btn-sm"
          aria-label="Previous lesson"
          disabled={prevLessonId(lesson.id) === null}
          onclick={() => onSelectLesson(prevLessonId(lesson.id)!)}
        >
          ‹
        </button>
        <button
          class="btn btn-ghost btn-sm"
          aria-label="Next lesson"
          disabled={nextLessonId(lesson.id) === null}
          onclick={() => onSelectLesson(nextLessonId(lesson.id)!)}
        >
          ›
        </button>
      </div>
      <h2 class="card-title mx-auto truncate">{lesson.title}</h2>
      <button class="btn btn-ghost btn-sm" onclick={onOpenLessons}>Lessons</button>
    </div>

    <!-- Bottom-right corner of the panel, below the header's Lessons button.
         The body content is centered, so the corner stays free. -->
    <button
      class="btn btn-ghost btn-sm absolute right-4 bottom-4"
      onclick={onOpenStats}
    >
      Stats
    </button>

    <div
      bind:this={textEl}
      class="h-30 w-full overflow-hidden whitespace-pre-wrap text-left text-2xl leading-10"
    >
        {#each snapshot.target.split("") as targetChar, i}
        {@const typed = snapshot.typed[i]}
        {@const isCurrent = i === snapshot.index}
        {@const isPending = i > snapshot.index}
        <span
          class="rounded px-0.5 {typed
            ? typed.correct
              ? 'text-success'
              : 'bg-error text-error-content'
            : isCurrent
              ? 'bg-primary text-primary-content underline'
              : isPending
                ? 'text-base-content/40'
                : ''}"
        >
          {targetChar}
        </span>
      {/each}

      <!-- Bottom padding for the scroll window: without it the scrollable
           overflow is only (lines − 3) tall, so the last lines could never
           align to the top. Two blank lines = window height minus one line. -->
      <div class="h-20" aria-hidden="true"></div>
    </div>

    {#if snapshot.phase !== "finished"}
      <p class="grow-0 text-sm text-base-content/70">
        {snapshot.index} / {snapshot.target.length}
      </p>
    {/if}

    <div class="flex flex-1 flex-col items-center justify-center gap-3">
      {#if snapshot.phase === "finished"}
        <div class="stats stats-vertical shadow sm:stats-horizontal">
          <div class="stat py-1.5">
            <div class="stat-title">Accuracy</div>
            <div class="stat-value text-xl">{metrics.accuracyPct}%</div>
          </div>
          <div class="stat py-1.5">
            <div class="stat-title">WPM</div>
            <div class="stat-value text-xl">{metrics.wpm}</div>
          </div>
          <div class="stat py-1.5">
            <div class="stat-title">Errors</div>
            <div class="stat-value text-xl">{metrics.errorCount}</div>
          </div>
          <div class="stat py-1.5">
            <div class="stat-title">Best</div>
            <div class="stat-value text-xl {newBest ? 'text-success' : ''}">
              {best ? best.wpm : "—"}
            </div>
          </div>
        </div>
      {/if}

      <!-- Always visible: a run can be restarted mid-lesson, not just after
           finishing. -->
      <button class="btn btn-primary btn-sm" onclick={restart}>Restart</button>
    </div>
  </div>
</div>
