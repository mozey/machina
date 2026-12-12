<script lang="ts">
  import { onMount } from "svelte";
  import { System } from "@wailsio/runtime";
  import Exercise from "./lib/exercise/Exercise.svelte";
  import Keyboard from "./lib/keyboard/Keyboard.svelte";
  import MethodPicker from "./lib/keyboard/MethodPicker.svelte";
  import {
    FINGER_LABELS,
    fingerForCode,
    type FingerMethod,
  } from "./lib/keyboard/fingers.ts";
  import { charToKey } from "./lib/keyboard/chars.ts";
  import Stats from "./lib/stats/Stats.svelte";
  import Lessons from "./lib/curriculum/Lessons.svelte";
  import { DEFAULT_LESSON, LESSONS } from "./lib/curriculum/lessons.ts";
  import type { Lesson } from "./lib/exercise/lesson.ts";
  import {
      mergeLessons,
      type CustomLesson,
    } from "./lib/curriculum/customLessons.ts";
  import {
      parseExerciseState,
      type PersistedExerciseState,
    } from "./lib/exercise/persist.ts";

  type Page = "tutor" | "lessons" | "stats";

  let page = $state<Page>("tutor");
  let isMac = $state(false);
  let selectedLessonId = $state(DEFAULT_LESSON.id);
  let fingerMethod = $state<FingerMethod>("regular");
  // Next character to type, reported by Exercise so the keyboard can show the
  // finger hint. Null before typing starts and when a run finishes.
  let nextChar = $state<string | null>(null);
  // User-created lessons, kept raw and merged with the built-in catalog in a
  // derived. Empty in browser mode (no backend to persist them).
  let customLessonsRaw = $state<CustomLesson[]>([]);
  // The persisted in-progress exercise run, parsed once from settings after
  // the restore fetch; null in browser mode or on a first run.
  let savedExerciseState = $state<PersistedExerciseState | null>(null);

  // The Wails binding, loaded lazily so the UI still renders in a plain
  // browser (backend null: no persistence, first-run behavior).
  let backend: typeof import("../bindings/machina") | null = $state(null);
  // Gates persistence until the stored UI state has been restored, so the
  // defaults are never written over real state before that.
  let restored = $state(false);

  const allLessons = $derived(mergeLessons(LESSONS, customLessonsRaw));

  // Name of the finger that types the next character; null when unmappable.
  // Rendered under the keyboard with a reserved line height (no layout shift).
  const fingerLabel = $derived.by(() => {
    const mapped = charToKey(nextChar ?? "");
    if (!mapped) return null;
    return FINGER_LABELS[fingerForCode(mapped.code, fingerMethod)];
  });

  const selectedLesson = $derived(
    allLessons.find((l) => l.id === selectedLessonId) ?? DEFAULT_LESSON,
  );

  // Restore rules: a missing key means first run (show the lessons list); an
  // unrecognized value falls back safely when the page union or lesson
  // catalog changes across versions.
  function restorePage(value: string | undefined): Page {
    if (value === undefined) return "lessons";
    return value === "tutor" || value === "lessons" || value === "stats" ? value : "tutor";
  }

  function restoreLessonId(value: string | undefined, lessons: readonly Lesson[]): string {
    if (value === undefined) return DEFAULT_LESSON.id;
    return lessons.some((l) => l.id === value) ? value : DEFAULT_LESSON.id;
  }

  function restoreFingerMethod(value: string | undefined): FingerMethod {
    return value === "alternative" || value === "mozey" ? value : "regular";
  }

  // Persist UI state as it changes so the app reopens where the user left
  // off. Fire-and-forget with errors swallowed, matching the app's other
  // binding calls.
  $effect(() => {
    if (!restored || !backend) return;
    void backend.AppService.SetSetting("page", page).catch(() => {});
    void backend.AppService.SetSetting("lesson_id", selectedLessonId).catch(() => {});
    void backend.AppService.SetSetting("finger_method", fingerMethod).catch(() => {});
  });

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

    try {
      // Load the Wails runtime lazily so the rest of the UI still renders in a
      // plain browser, where the Wails runtime isn't available. The native
      // "Navigate" menu items emit a `navigate` event we use to switch pages.
      const { Events } = await import("@wailsio/runtime");
      Events.On("navigate", (event) => {
        const data = event.data;
        if (data === "tutor" || data === "lessons" || data === "stats") page = data;
      });

      // Restore the persisted UI state (last page and selected lesson) before
      // anything is written back. Custom lessons load first so the restored
      // lesson_id can be validated against the merged catalog.
      backend = await import("../bindings/machina");
      try {
        customLessonsRaw = (await backend.AppService.CustomLessons()) ?? [];
      } catch {
        customLessonsRaw = [];
      }
      const settings = (await backend.AppService.GetSettings()) ?? {};
      page = restorePage(settings["page"]);
      selectedLessonId = restoreLessonId(settings["lesson_id"], allLessons);
      fingerMethod = restoreFingerMethod(settings["finger_method"]);
      savedExerciseState = parseExerciseState(settings["exercise_state"], allLessons);
      restored = true;
    } catch {
      // Browser mode: no Wails runtime; degrade to the first-run behavior
      // (lessons list).
      page = "lessons";
      restored = true;
    }
  });
</script>

<main class="flex h-full flex-col overflow-hidden bg-base-300 p-8">
  {#if isMac}
    <div class="h-12.5 [--wails-draggable:drag]" aria-hidden="true"></div>
  {/if}

  <div class="flex flex-1 flex-col items-center justify-center gap-4 overflow-hidden">
    {#if page === "tutor"}
      <Exercise
        lesson={selectedLesson}
        savedState={savedExerciseState}
        onSelectLesson={(id) => (selectedLessonId = id)}
        onOpenLessons={() => (page = "lessons")}
        onNextCharChange={(c) => (nextChar = c)}
      />
      <!-- Finger label + method picker stacked under the keyboard. The label
           keeps a reserved line height so its content changes never shift the
           layout; the 780px window leaves slack for the finished-state UI. -->
      <div class="flex flex-col items-center gap-1">
        <Keyboard nextChar={nextChar} method={fingerMethod} />
        <p class="h-5 text-sm leading-5 text-base-content/70" aria-live="polite">
          {fingerLabel ?? ""}
        </p>
        <MethodPicker method={fingerMethod} onToggle={(m) => (fingerMethod = m)} />
      </div>
    {:else if page === "lessons"}
      <Lessons
        onSelectLesson={(id) => ((selectedLessonId = id), (page = "tutor"))}
        onClose={() => (page = "tutor")}
        lessons={allLessons}
        onCustomLessonsChanged={() => {
          if (!backend) return;
          backend.AppService
            .CustomLessons()
            .then((custom) => (customLessonsRaw = custom ?? []))
            .catch(() => {});
        }}
      />
    {:else}
      <Stats />
    {/if}
  </div>
</main>
