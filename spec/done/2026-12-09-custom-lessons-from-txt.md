# Custom lessons (create from txt file, edit, delete)

Status: done
Created: 2026-12-09

## Context

Users want to practise their own content. Today the lesson catalog is hardcoded in `frontend/src/lib/curriculum/lessons.ts` and the Lessons panel (`frontend/src/lib/curriculum/Lessons.svelte`) renders it read-only. This feature adds user-created lessons: a "+ Add lesson" button opens a form with a description, a text area for the lesson content (or a file upload toggle), and a Save button. Saved custom lessons appear in the list with an Edit button, and the form has a Delete button when editing a saved lesson.

Relevant files:

- `frontend/src/lib/exercise/lesson.ts` — the `Lesson` model and closed `LessonCategory` union.
- `frontend/src/lib/curriculum/lessons.ts` — built-in catalog, `nextLessonId`/`prevLessonId`.
- `frontend/src/lib/curriculum/Lessons.svelte` — the lessons list page.
- `frontend/src/App.svelte` — owns `selectedLessonId`, restores `page`/`lesson_id` from settings, resolves `selectedLesson`.
- `frontend/src/lib/exercise/Exercise.svelte` — consumes `lesson.text`; prev/next buttons use `nextLessonId`/`prevLessonId`.
- `db.go` — schema + migrations (`meta.schema_version`, currently 3).
- `appservice.go` — `AppService` methods exposed to the frontend via Wails bindings.
- `results.go`, `store_test.go` — store CRUD patterns and Go test conventions.
- `frontend/src/lib/stats/Stats.svelte` — `lessonTitle(id)` falls back to the raw id for unknown lessons.

Design decisions (with rejected alternatives):

- **Storage: new SQLite table `custom_lessons`, schema version 4.** Follows the existing migration pattern in `db.go` (results = v2, settings = v3). Rejected: stuffing JSON into the `settings` key/value table — unqueryable and inconsistent with how results are stored.
- **Newlines are preserved in custom lessons; Enter becomes typeable.** Paragraphs are the point of custom text lessons, so the original idea of collapsing all whitespace (newlines included) to single spaces was rejected — it would flatten paragraphs. The fix is in the input mapping, not the engine: `input.ts` maps Enter to an insert of `"\n"`, but only when the target contains newlines (new `allowNewline` option), so built-in single-line lessons behave exactly as before. Matching stays strict equality — a line break must be typed with Enter. Rejected: lenient matching where Space also matches a target `"\n"` — it inflates accuracy, rewards typing through paragraph breaks with the wrong key, and adds a special case to the engine for no real gain. Other untypeable whitespace is still normalized on save: CRLF/CR becomes LF, runs of spaces/tabs collapse to a single space, whitespace around newlines is trimmed, and the ends are trimmed. Consecutive newlines are kept so blank-line paragraph breaks survive.
- **File upload uses a plain `<input type="file" accept=".txt,text/plain">` + `FileReader` in the webview.** WKWebView (macOS) and WebView2 (Windows) show the native file picker for file inputs, so no Go-side dialog binding is needed. Rejected: Wails runtime dialog APIs — extra binding surface for no gain.
- **`"custom"` is added to the `LessonCategory` union** rather than making `category` optional; the exercise and list UI already render `category` as a badge.
- **Custom lessons are listed after the built-ins** (own block, "custom" badge). `nextLessonId`/`prevLessonId` stay built-in-only, so prev/next are disabled while a custom lesson is open. Rejected: interleaving custom lessons into the teaching progression — it would break the canonical-order test in `frontend/src/lib/curriculum/curriculum.test.ts` and the progression semantics.
- **Deleting a custom lesson keeps its `results` rows.** History integrity; `Stats.svelte` already falls back to showing the raw lesson id for unknown ids. Rejected: cascade-delete results — destroys history the user may want.
- **In browser mode (no Wails backend) the Add/Edit/Delete UI is hidden**, matching the existing pattern where the best-result column is omitted when `backend` is null — there is no persistence to back the form.
- **Text is capped at 10,000 characters after normalization.** The exercise renders one `<span>` per character; an unbounded uploaded file (e.g. a whole novel) would freeze the webview. 10,000 chars ≈ 30+ minutes of typing, far beyond one sitting.
- **`App.svelte` owns the custom-lessons state**, because it needs it for `selectedLesson` resolution and `lesson_id` restore; `Lessons.svelte` receives it as a prop plus an `onChanged` refresh callback. Rejected: Lessons.svelte owning the data — App would still need a copy for selection, creating two sources of truth.
- **IDs are generated in Go**: `custom-` + 16 random bytes hex-encoded (`crypto/rand`). The `custom-` prefix makes ids visually distinguishable and cannot collide with built-in kebab-case ids.

## Constraints

- Built-in lessons and their behavior must not change: `createExercise` keeps consuming `lesson.text` directly, and Enter must remain a no-op for the single-line built-in lessons (the new `allowNewline` input option defaults to off).
- Keep the Deno + Vite toolchain: no Node/npm, tasks live in `frontend/deno.json`.
- Follow the existing migration style in `db.go` (versioned `if version < N` blocks, `CREATE TABLE IF NOT EXISTS`, bump `meta.schema_version`).
- Follow the existing Go test conventions in `store_test.go` (temp-dir stores via `openTestStore`-style helpers, table-free plain asserts).
- Follow the existing Svelte 5 runes style (`$state`, `$derived`, `$effect`, `$props`) and daisyUI component classes used in `Lessons.svelte`.
- Backend bindings are generated, not hand-written: after changing `AppService`, regenerate with `wails3 generate bindings` from the repo root (see README's Deviations table). `frontend/bindings/` is generated output.
- Do not stage or commit anything.

## Plan

- [x] Step 1 — Go store layer, red→green. Write failing tests in a new `lessons_test.go` (reusing the helper style of `store_test.go`): (a) fresh database is at schema version 4 and has a `custom_lessons` table — update the existing version assertions in `store_test.go` (`TestFreshDatabaseIsAtVersion3...`, `TestV1DatabaseMigratesToVersion3...`, `TestV2DatabaseMigratesToVersion3...`) to expect 4; (b) `SaveCustomLesson` with an empty id creates a row and returns a `CustomLesson` whose `ID` has the `custom-` prefix and non-zero `CreatedAt`/`UpdatedAt`; (c) `CustomLessons` returns saved lessons ordered by `created_at` ascending, and an empty non-nil slice on a fresh database; (d) `SaveCustomLesson` with an existing id updates `Title`/`Text`, keeps `CreatedAt`, and does not duplicate the row; (e) `DeleteCustomLesson` removes the row; deleting an unknown id returns an error. Confirm red (`go test ./...` fails), then implement: migration block `if version < 4` in `db.go` creating `custom_lessons (id TEXT PRIMARY KEY, title TEXT NOT NULL, text TEXT NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL)`, and a new `lessons.go` with the `CustomLesson` struct (json tags: `id`, `title`, `text`, `createdAt`, `updatedAt`) and `Store` methods `CustomLessons() ([]CustomLesson, error)`, `SaveCustomLesson(id, title, text string) (CustomLesson, error)` (empty id → generate `custom-<hex>` via `crypto/rand`, set both timestamps from `time.Now().UnixMilli()`; non-empty id → update, error if the id does not exist), `DeleteCustomLesson(id string) error`. Confirm green.
- [x] Step 2 — Go service + bindings. Add thin `AppService` methods to `appservice.go` mirroring the store (`CustomLessons`, `SaveCustomLesson`, `DeleteCustomLesson`), matching the delegation style of the existing methods. Regenerate bindings with `wails3 generate bindings` from the repo root and verify `frontend/bindings/machina/` now exposes the three methods and the `CustomLesson` model. Confirm `go build ./...` and `go vet ./...` pass.
- [x] Step 3 — Frontend types + pure helpers, red→green. Write failing tests in `frontend/src/lib/curriculum/customLessons.test.ts` (Deno.test style, mirroring `curriculum.test.ts`): (a) `normalizeLessonText` converts `\r\n` and `\r` to `\n`, collapses runs of spaces/tabs to a single space, removes whitespace adjacent to newlines, trims the ends, and preserves newline characters (consecutive newlines kept, so blank-line paragraph breaks survive); (b) text that is empty or whitespace-only normalizes to `""`; (c) `mergeLessons(builtin, custom)` returns builtin lessons unchanged first, then custom lessons mapped to `Lesson` objects with `category: "custom"` in the order given. Confirm red (`cd frontend && deno task test` fails), then implement `frontend/src/lib/curriculum/customLessons.ts` with `normalizeLessonText(raw: string): string` and `mergeLessons(builtin: Lesson[], custom: CustomLesson[]): Lesson[]`, and add `"custom"` to the `LessonCategory` union in `frontend/src/lib/exercise/lesson.ts`. The `CustomLesson` type mirrors the Go model (`id`, `title`, `text`, `createdAt`, `updatedAt`) — import it from the generated bindings if available, otherwise declare it locally in `customLessons.ts`. Confirm green.
- [x] Step 4 — Input: typeable Enter, red→green. Write failing tests in `frontend/src/lib/exercise/input.test.ts`: `keyEventToAction("Enter", ...)` returns `{ type: "ignore" }` by default and `{ type: "insert", char: "\n" }` when the new `allowNewline` option is set; other multi-char keys (e.g. "Shift") stay ignored in both modes. Confirm red, then implement: add an optional options parameter to `keyEventToAction` (`{ allowNewline?: boolean }`, default off) that maps `"Enter"` to `{ type: "insert", char: "\n" }` when set. Wire it in `frontend/src/lib/exercise/Exercise.svelte`: pass `{ allowNewline: lesson.text.includes("\n") }` from `onKeyDown`. The engine needs no changes — a typed `"\n"` already matches a target `"\n"` by strict equality. Confirm green.
- [x] Step 5 — Lessons panel UI. Extend `frontend/src/lib/curriculum/Lessons.svelte`: new props `customLessons: Lesson[]` and `onCustomLessonsChanged: () => void` alongside the existing ones. Render the custom lessons after the built-in `<ul>` block (or as a second `<ul>` under a small divider/heading), each row showing title, a `custom` badge, best-result stats (same `bestFor` lookup — it works because results are keyed by lesson id), and an Edit (✎) button that opens the form. Add a "+ Add lesson" button in the header row next to the close button; both it and the Edit buttons render only when `backend` is non-null. The form is a daisyUI modal dialog with: a text input for the description (title), a textarea for the content, a toggle between "Type text" and "Upload file" modes (in upload mode an `<input type="file" accept=".txt,text/plain">`; on change, read the file with `FileReader.readAsText` and put its content into the same text state so the user can review/edit before saving), a Save button, a Cancel button, and — only when editing an existing lesson — a Delete button with a confirmation step (`confirm()` is acceptable). On save: normalize with `normalizeLessonText`, validate (title non-empty, normalized text non-empty, length ≤ 10,000 chars — show an inline error message otherwise), call `backend.AppService.SaveCustomLesson(editingId ?? "", title, text)`, then call `onCustomLessonsChanged()` and close. On delete: call `backend.AppService.DeleteCustomLesson(id)`, then `onCustomLessonsChanged()` and close. Escape closes the form without saving (the existing page-level Escape handler closes the whole panel — stop the form's keydown from propagating while the modal is open).
- [x] Step 6 — App integration. In `frontend/src/App.svelte`: add `customLessons` state loaded in `onMount` from `backend.AppService.CustomLessons()` (mapped through `mergeLessons` with `LESSONS`, or kept raw and merged in a `$derived`); load it before restoring settings so `restoreLessonId` can validate against the merged set — update `restoreLessonId` to accept ids present in either `LESSONS` or the loaded custom lessons. Resolve `selectedLesson` from the merged list (existing fallback to `DEFAULT_LESSON` already covers a deleted lesson id). Pass `customLessons` (merged `Lesson[]`) and an `onCustomLessonsChanged` callback (re-fetch from the backend) to `Lessons`. Keep browser-mode behavior: on binding import failure, custom lessons stay empty and the Add/Edit UI is hidden inside Lessons.svelte.
- [x] Step 7 — Docs. No README workflow changes are needed (this feature adds no new Deno/Wails workflow deviation), but confirm the README's Deviations table still matches reality after regenerating bindings; touch it only if something drifted.

## Validation

```sh
# Go store + service tests (from repo root)
go test ./...

# Frontend unit tests
cd frontend && deno task test

# Full build produces bin/machina
wails3 build
```

Note: `go test` needs write access to the Go caches (`$GOPATH/pkg/mod`, `$GOCACHE`, defaulting to `$HOME/go` and `$HOME/Library/Caches/go-build`) — request those paths if the sandbox blocks it.

Manual checks (run `./bin/machina`):

1. Lessons panel shows "+ Add lesson"; clicking it opens the form with an empty description and text area.
2. Saving with an empty description or empty/whitespace-only text shows an inline error and does not close the form.
3. Type multi-line text with paragraph breaks into the textarea, save, select the lesson: the exercise renders the paragraphs on separate lines; pressing Enter at a line break advances and counts as correct; typing Space there is marked as an error; the lesson is completable.
4. Toggle to "Upload file", pick a multi-line `.txt` file: its content lands in the text field with paragraphs preserved (CRLF normalized to LF, tabs and space runs collapsed); save and run it.
5. Open a built-in lesson and press Enter mid-exercise: nothing is inserted (behavior unchanged).
5. The custom lesson appears in the list after the built-ins with a `custom` badge and an Edit button; its best result appears after completing a run.
6. Edit the lesson, change the title, save: the list shows the new title and no duplicate row appears.
7. Edit the lesson, Delete, confirm: it disappears from the list; if it was the selected lesson, the app falls back to the default lesson.
8. Restart the app: a previously selected custom lesson is restored (lesson_id restore works for custom ids).
9. Stats history still shows runs recorded against a deleted custom lesson (raw id fallback).
10. `cd frontend && deno task dev` in a plain browser: the Add/Edit UI is hidden and the lessons list renders without errors.

## Deviations & notes

- **Bindings need `-ts`.** Plain `wails3 generate bindings` emitted `.js` files (wiping the `.ts` ones); the repo's bindings are TypeScript, so the command is `wails3 generate bindings -ts`. The README's Deviations table row was updated accordingly (Step 7 touched the README after all — this was the drift).
- **`go build ./...` / `go vet ./...` fail on the pre-existing `build/ios` package** (its entry point is `main.m`, gated by iOS build tags — unrelated to this change). `go build .` / `go vet .` on the main package pass, as do `go test ./...` and `wails3 build`.
- **`CustomLesson` is declared locally in `customLessons.ts`** (the plan allowed this): the generated class module imports the Wails runtime, which would drag backend dependencies into the pure helpers and their Deno tests.
- **`normalizeLessonText` collapses 3+ consecutive newlines to a single blank-line break (`\n\n`)**, so blank-line paragraph breaks survive without unbounded blank lines from pasted documents.
- **Follow-up (same session, user review): custom lessons sort above the built-ins, most recently added on top, in the same single list.** `mergeLessons` now returns custom (sorted by `createdAt` descending) before the built-ins, and the "Custom" heading + second `<ul>` were dropped — one list, one set of rows. Custom rows use a `div[role=button]` wrapper (styled identically to the built-in rows by the daisyUI menu item selector) so the Edit (✎) button can sit inside the row's trailing cluster instead of breaking the row alignment as a sibling. `App.svelte` passes the merged list as the `lessons` prop.
- **Escape handling is layered**: the window-level handler closes the form (not the panel) while the modal is open, and the modal also stops keydown propagation as a second guard.
- **`parseExerciseState` and `restoreLessonId` now validate against the merged catalog** (built-ins + custom), so an in-progress run and a restored `lesson_id` survive for custom lessons too.

(Manual checks 1–10 in the Validation section were not run — no GUI session; `deno task test` (84 tests), `go test ./...`, and `wails3 build` all pass.)
