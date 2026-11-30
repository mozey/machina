<script lang="ts">
  import { DEMO_LESSON } from "./lesson.ts";
  import { createExercise, type ExerciseSnapshot } from "./engine.ts";
  import { computeMetrics } from "./metrics.ts";
  import { keyEventToAction } from "./input.ts";

  const exercise = createExercise(DEMO_LESSON.text);

  // Svelte-reactive mirror of the pure engine. Reassigned after every mutation
  // so the view re-renders; the engine remains the source of truth.
  let snapshot = $state<ExerciseSnapshot>(exercise.snapshot());

  const metrics = $derived(computeMetrics(snapshot));

  function refresh() {
    snapshot = exercise.snapshot();
  }

  function restart() {
    exercise.reset();
    refresh();
  }

  function onKeyDown(event: KeyboardEvent) {
    const action = keyEventToAction(event.key, event.repeat, {
      ctrl: event.ctrlKey,
      meta: event.metaKey,
      alt: event.altKey,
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
</script>

<div class="card flex-1 min-h-0 w-full max-w-3xl overflow-hidden bg-base-100 shadow-xl">
  <div class="card-body items-center text-center gap-4">
    <h2 class="card-title">{DEMO_LESSON.title}</h2>

    <div class="w-full whitespace-pre-wrap text-left text-2xl leading-relaxed">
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
          {targetChar === " " ? "\u00a0" : targetChar}
        </span>
      {/each}
    </div>

    <p class="grow-0 text-sm text-base-content/70">
      {snapshot.index} / {snapshot.target.length}
    </p>

    <div class="flex flex-1 flex-col items-center justify-center gap-4">
      {#if snapshot.phase === "ready"}
        <p class="text-base-content/70">Type to start</p>
      {:else if snapshot.phase === "finished"}
        <div class="stats stats-vertical shadow sm:stats-horizontal">
          <div class="stat">
            <div class="stat-title">Accuracy</div>
            <div class="stat-value">{metrics.accuracyPct}%</div>
          </div>
          <div class="stat">
            <div class="stat-title">WPM</div>
            <div class="stat-value">{metrics.wpm}</div>
          </div>
          <div class="stat">
            <div class="stat-title">Errors</div>
            <div class="stat-value">{metrics.errorCount}</div>
          </div>
        </div>

        <button class="btn btn-primary" onclick={restart}>Restart</button>
      {/if}
    </div>
  </div>
</div>
