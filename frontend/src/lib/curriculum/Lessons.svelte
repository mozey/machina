<script lang="ts">
  import { onMount } from "svelte";
  import type { Lesson } from "../exercise/lesson.ts";
  import { normalizeLessonText } from "./customLessons.ts";
  import type { LessonBest } from "../../../bindings/machina/models.ts";

  let {
    onSelectLesson,
    onClose,
    lessons = [],
    onCustomLessonsChanged,
  }: {
    onSelectLesson: (id: string) => void;
    onClose: () => void;
    // The full merged list: custom lessons (most recently added first) above
    // the built-in catalog (teaching order).
    lessons: Lesson[];
    onCustomLessonsChanged: () => void;
  } = $props();

  // The Wails binding, loaded lazily so the list still renders in a plain
  // browser (backend null: the best-result column and the Add/Edit UI are
  // omitted — there is no persistence to back the form).
  let backend: typeof import("../../../bindings/machina") | null = $state(null);
  let bests = $state<LessonBest[]>([]);
  let loaded = $state(false);

  // The Add/Edit form. editingId is null when adding a new lesson.
  let formOpen = $state(false);
  let editingId = $state<string | null>(null);
  let formTitle = $state("");
  let formText = $state("");
  let uploadMode = $state(false);
  let formError = $state("");
  // Name of the file loaded in upload mode; shown because the file input is
  // cleared after each pick (so the same file can be re-picked after editing
  // it on disk, which would otherwise fire no change event).
  let formFileName = $state("");
  // The hidden file input, driven by the "Choose file…" button.
  let fileInput = $state<HTMLInputElement>();
  // Delete is a two-step in-modal confirmation: window.confirm() is not
  // implemented by WKWebView without a UI delegate (it returns false
  // silently), so a native dialog cannot be relied on.
  let confirmingDelete = $state(false);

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
  // its global keydown listener cannot interfere. While the form modal is
  // open, Escape closes only the form; the modal also stops keydown
  // propagation so the panel handler never sees form keystrokes.
  $effect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (formOpen) {
        if (event.key === "Escape") closeForm();
        return;
      }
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

  function openAddForm() {
    editingId = null;
    formTitle = "";
    formText = "";
    uploadMode = false;
    formError = "";
    formFileName = "";
    confirmingDelete = false;
    formOpen = true;
  }

  function openEditForm(lesson: Lesson) {
    editingId = lesson.id;
    formTitle = lesson.title;
    formText = lesson.text;
    uploadMode = false;
    formError = "";
    formFileName = "";
    confirmingDelete = false;
    formOpen = true;
  }

  function closeForm() {
    formOpen = false;
    confirmingDelete = false;
  }

  function onFormKeyDown(event: KeyboardEvent) {
    // Keep form keystrokes (Escape included) away from the panel-level
    // handler; the window listener above already covers the modal case.
    event.stopPropagation();
    if (event.key === "Escape") closeForm();
  }

  function onFileChosen(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    formFileName = file.name;
    const reader = new FileReader();
    reader.onload = () => {
      formText = typeof reader.result === "string" ? reader.result : "";
    };
    reader.onerror = () => {
      formFileName = "";
      formError = "Could not read the file.";
    };
    reader.readAsText(file);
    // Allow picking the same file again after editing it on disk.
    input.value = "";
  }

  async function saveForm() {
    const title = formTitle.trim();
    const text = normalizeLessonText(formText);
    if (!title) {
      formError = "Enter a description for the lesson.";
      return;
    }
    if (!text) {
      formError = "Enter or upload the text to practise.";
      return;
    }
    if (text.length > 10_000) {
      formError = `The text is ${text.length.toLocaleString()} characters; the limit is 10,000.`;
      return;
    }
    if (!backend) return;
    try {
      await backend.AppService.SaveCustomLesson(editingId ?? "", title, text);
    } catch {
      formError = "Saving failed; try again.";
      return;
    }
    formOpen = false;
    onCustomLessonsChanged();
  }

  async function deleteLesson() {
    if (!backend || !editingId) return;
    try {
      await backend.AppService.DeleteCustomLesson(editingId);
    } catch {
      formError = "Deleting failed; try again.";
      confirmingDelete = false;
      return;
    }
    formOpen = false;
    onCustomLessonsChanged();
  }
</script>

<div class="card flex-1 min-h-0 w-full max-w-3xl overflow-hidden bg-base-100 shadow-xl">
  <div class="card-body items-center gap-2 p-4">
    <div class="flex w-full items-center justify-between">
      <h2 class="card-title">Lessons</h2>
      <div class="flex items-center gap-1">
        {#if backend}
          <button class="btn btn-ghost btn-sm" onclick={openAddForm}>+ Add lesson</button>
        {/if}
        <button class="btn btn-ghost btn-sm" aria-label="Close lessons" onclick={onClose}>
          ✕
        </button>
      </div>
    </div>

    <ul class="w-full menu rounded-box bg-base-200/50 p-1">
      {#each lessons as lesson (lesson.id)}
        {#if lesson.category === "custom"}
          <!-- Row for a custom lesson: a div wrapper (styled identically to the
               button rows by the daisyUI menu item selector) so the Edit
               button can live inside the row's trailing cluster. -->
          <li>
            <div
              role="button"
              tabindex="0"
              class="flex items-center justify-between"
              onclick={() => onSelectLesson(lesson.id)}
              onkeydown={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                  e.preventDefault();
                  onSelectLesson(lesson.id);
                }
              }}
            >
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
                {#if backend}
                  <button
                    class="btn btn-ghost btn-sm"
                    aria-label="Edit {lesson.title}"
                    onclick={(e) => {
                      e.stopPropagation();
                      openEditForm(lesson);
                    }}
                  >
                    ✎
                  </button>
                {/if}
              </span>
            </div>
          </li>
        {:else}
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
        {/if}
      {/each}
    </ul>
  </div>
</div>

{#if formOpen}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_static_element_interactions -->
  <div class="modal modal-open" role="dialog" aria-modal="true" aria-label="Custom lesson form" onkeydown={onFormKeyDown}>
    <div class="modal-box">
      <h3 class="card-title">{editingId ? "Edit lesson" : "Add lesson"}</h3>
      <div class="mt-3 flex flex-col gap-3 text-left">
        <div class="flex flex-col gap-1">
          <label class="text-sm text-base-content/70" for="lesson-title">Description</label>
          <input
            id="lesson-title"
            class="input w-full"
            bind:value={formTitle}
            placeholder="e.g. My practice paragraph"
          />
        </div>

        <div class="flex flex-col gap-1">
          <label class="text-sm text-base-content/70" for="lesson-text">Content</label>
          {#if !uploadMode}
            <textarea
              id="lesson-text"
              class="textarea w-full h-40"
              bind:value={formText}
              placeholder="Type the text to practise, or toggle upload below"
            ></textarea>
          {:else}
            <p class="text-sm text-base-content/60">
              Pick a .txt file below; its content fills the lesson text.
            </p>
          {/if}
        </div>

        <div class="flex items-center gap-3">
          <label class="flex cursor-pointer items-center gap-2 text-sm">
            <input
              type="checkbox"
              class="toggle toggle-sm"
              bind:checked={uploadMode}
            />
            Upload file
          </label>
          {#if uploadMode}
            <div class="flex flex-1 flex-col gap-1">
              <!-- The native input is hidden: its "no file selected" caption
                   cannot be trusted (the input is cleared after each pick so
                   the same file can be re-picked). Our own button drives it. -->
              <button class="btn btn-xs w-fit" onclick={() => fileInput?.click()}>
                Choose file…
              </button>
              <input
                bind:this={fileInput}
                type="file"
                accept=".txt,text/plain"
                class="hidden"
                onchange={onFileChosen}
              />
              {#if formFileName}
                <p class="text-xs text-base-content/70">Loaded: {formFileName}</p>
              {/if}
            </div>
          {/if}
        </div>

        {#if formError}
          <p class="text-sm text-error" role="alert">{formError}</p>
        {/if}
      </div>

      <div class="modal-action">
        {#if editingId && confirmingDelete}
          <button class="btn btn-error btn-sm" onclick={deleteLesson}>Confirm delete</button>
          <button class="btn btn-ghost btn-sm" onclick={() => (confirmingDelete = false)}>
            Keep
          </button>
        {:else if editingId}
          <button class="btn btn-outline btn-error btn-sm" onclick={() => (confirmingDelete = true)}>
            Delete
          </button>
        {/if}
        <button class="btn btn-ghost btn-sm" onclick={closeForm}>Cancel</button>
        <button class="btn btn-primary btn-sm" onclick={saveForm}>Save</button>
      </div>
    </div>
    <!-- svelte-ignore a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
    <div class="modal-backdrop" onclick={closeForm} aria-hidden="true"></div>
  </div>
{/if}
