<script lang="ts">
  import { onMount } from "svelte";
  import { System } from "@wailsio/runtime";
  import Exercise from "./lib/exercise/Exercise.svelte";
  import Keyboard from "./lib/keyboard/Keyboard.svelte";
  import Stats from "./lib/stats/Stats.svelte";
  import Lessons from "./lib/curriculum/Lessons.svelte";
  import { DEFAULT_LESSON, LESSONS } from "./lib/curriculum/lessons.ts";

  let page = $state<"tutor" | "lessons" | "stats">("tutor");
  let isMac = $state(false);
  let selectedLessonId = $state(DEFAULT_LESSON.id);

  const selectedLesson = $derived(
    LESSONS.find((l) => l.id === selectedLessonId) ?? DEFAULT_LESSON,
  );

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
    } catch {
      // Browser mode: no Wails runtime; stay on the tutor page.
    }
  });
</script>

<main class="flex h-full flex-col overflow-hidden bg-base-300 p-8">
  {#if isMac}
    <div class="h-12.5 [--wails-draggable:drag]" aria-hidden="true"></div>
  {/if}

  <div class="flex flex-1 flex-col items-center justify-center gap-8 overflow-hidden">
    {#if page === "tutor"}
      <Exercise
        lesson={selectedLesson}
        onSelectLesson={(id) => (selectedLessonId = id)}
        onOpenLessons={() => (page = "lessons")}
      />
      <Keyboard />
    {:else if page === "lessons"}
      <Lessons
        onSelectLesson={(id) => ((selectedLessonId = id), (page = "tutor"))}
        onClose={() => (page = "tutor")}
      />
    {:else}
      <Stats />
    {/if}
  </div>
</main>
