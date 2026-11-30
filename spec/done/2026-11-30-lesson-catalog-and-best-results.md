# Lesson catalog and per-lesson best results

Status: done
Created: 2026-11-30

## Context

The app currently types a single hard-coded `DEMO_LESSON` (`frontend/src/lib/exercise/lesson.ts`). The done plan `spec/done/2026-08-15-typing-exercises.md` explicitly deferred a curriculum and persistence, and sketched both: a lesson catalog (ordered lessons, selection UI) and a `results` table in SQLite for per-lesson history. This feature implements both together, because the requested per-lesson best results are meaningless without persistence.

Scope decisions (from the user):

1. **Plain lesson list, no unlock-on-complete.** The user can freely pick any lesson. `prerequisites` is not added.
2. **Per-lesson best results, persisted.** Best = the completed run with the highest net WPM for that lesson; its accuracy and date are shown with it. A "new personal best" badge appears when the just-finished run's WPM ties or beats the stored best. Rejected: tracking best-WPM and best-accuracy independently — two competing "bests" confuse the UI; WPM is the standard tutor metric.
3. **Real lesson content, drafted in this plan** (see Step 1). Drills and word lists are hand-written (short common-word lists are uncopyrightable facts). The sentences lesson uses public-domain texts (Austen, Dickens — Project Gutenberg), recorded in a source comment in the data file. Rejected: CC-BY/CC-BY-SA sources (e.g. Wiktionary frequency lists) — they impose attribution obligations for no benefit over public domain.
4. **Both selection UIs:** a lesson-list page and prev/next controls on the tutor card.

Key design decisions and rejected alternatives:

#### Lesson data lives in a new `frontend/src/lib/curriculum/` module; `Lesson` stays in `exercise/lesson.ts`

The engine consumes only `lesson.text` and must stay agnostic to the rest. The `Lesson` interface gains `category: LessonCategory`; the catalog (`LESSONS` array, `DEFAULT_LESSON`, `nextLessonId`/`prevLessonId` helpers) lives in `curriculum/lessons.ts`. `DEMO_LESSON` is removed (the pangram lesson replaces it as the "showcase" lesson) and `exercise/lesson.test.ts` is replaced by `curriculum/curriculum.test.ts`. Rejected: an explicit `order` field on `Lesson` — array order already encodes progression; a second source of truth invites drift. Rejected: a `fingerFocus` field now — nothing consumes it yet; add it when per-finger analytics land.

#### Selection state lives in `App.svelte`

`App.svelte` already owns the `page` state and coordinates pages; it also owns `selectedLessonId` and passes the lesson to `<Exercise>`. Rejected: a shared `.svelte.ts` store module — with only two consumers and one window, lifted state is simpler and matches the existing pattern.

#### The engine is recreated when the lesson changes

`Exercise.svelte` currently constructs the engine once from `DEMO_LESSON.text`. It takes a `lesson: Lesson` prop and rebuilds the engine whenever `lesson.id` changes (an `$effect` watching the prop), resetting the snapshot. The engine's contract is unchanged.

#### Persistence follows the sketch in the done plan

`db.go` migrates `schema_version` 1 → 2 and creates a `results` table; `AppService` gains `RecordResult`, `BestResults`, and `RecentResults`; bindings are regenerated with the existing task. The dataset is tiny, so "best per lesson" is computed in Go by scanning all rows and reducing, not in SQL. Rejected: a SQL MAX-with-correlated-subquery — harder to test and read for no performance benefit at this scale.

#### `ExerciseResult` is a struct passed to `RecordResult`

Wails v3 generates TS types for struct params, so one struct argument keeps the binding call readable. `completedAt` is Unix milliseconds (`int64`).

#### Dependency: the fixed-height lesson card plan

`spec/2026-11-30-fixed-height-lesson-card.md` (draft) also touches `frontend/src/lib/exercise/Exercise.svelte`. If it is implemented before this plan, preserve its fixed-height card layout: the new header row and finished-state additions must fit inside the card without changing its height behavior. If it is not yet implemented, this plan's changes must not reintroduce the keyboard-jump problem (keep additions compact).

## Constraints

- No runtime third-party dependencies; plain TypeScript for logic, unit-tested with `deno test`.
- No Node.js or npm; all tooling is Deno + Vite (see README for the non-standard workflows).
- The engine still consumes only `lesson.text`; do not couple it to catalog fields.
- Keyboard physical-key highlighting remains keyed on `KeyboardEvent.code`; character matching on `event.key` (unchanged).
- The window is fixed-size (1100×720, ~670px usable height on macOS): every page must fit without scrolling.
- Backend bindings are imported lazily (see `Stats.svelte`) so pure UI still renders in browser mode; all binding calls must degrade gracefully when the backend is unavailable.
- Do not add a workflow that changes the README's workflow list; this feature adds no new commands (note: `ARCHITECTURE.md` does get a small update, Step 8).
- Do not stage files or create git commits.

## Plan

- [x] Step 1 — (red) Create `frontend/src/lib/curriculum/curriculum.test.ts` asserting: `LESSONS` is non-empty; every lesson has a non-empty kebab-case `id`, non-empty `title` and `text`; `category` is one of the allowed values; lessons are grouped so that all lessons of a category appear contiguously and categories appear in the canonical order `home-row, top-row, bottom-row, numbers, words, mixed, sentences`; ids are unique; `DEFAULT_LESSON` is `LESSONS[0]`; `nextLessonId`/`prevLessonId` return the adjacent id or `null` at the ends. Confirm the tests fail (the module does not exist yet). (green) Add `category: LessonCategory` to the `Lesson` interface in `frontend/src/lib/exercise/lesson.ts` (export `type LessonCategory = "home-row" | "top-row" | "bottom-row" | "numbers" | "words" | "mixed" | "sentences"`), delete `DEMO_LESSON` and `exercise/lesson.test.ts`, and create `frontend/src/lib/curriculum/lessons.ts` with `LESSONS`, `DEFAULT_LESSON`, `nextLessonId(id: string): string | null`, `prevLessonId(id: string): string | null`, and a source comment for the public-domain sentences. Content (12 lessons, in order):
  - `home-fj` "Home row — f and j" (home-row): `fff jjj fjf jfj fjfj jfjf fjjj jjjf fjfj jffj`
  - `home-dk` "Home row — d and k" (home-row): `ddd kkk dkd kdk dkkd kddk dkdk kdkd dad sad ask`
  - `home-sl` "Home row — s and l" (home-row): `sss lll sls lsl sll lss slsl lsls lass alas salad`
  - `home-all` "Home row — all fingers" (home-row): `asdf jkl; asdf jkl; dad sad lad ask fall flask salad glass alas lass`
  - `top-reach` "Top row — reach" (top-row): `qwerty uiop qwe rty uio we you our out toy try pot wet quit type rep`
  - `top-words` "Top row words" (top-row): `type quiet trip port rope tire wire your tour output repertoire`
  - `bottom-reach` "Bottom row — reach" (bottom-row): `zxc vbn mnb zxcv bnm zxcvbn zip cab van ban cob bin nap map`
  - `bottom-words` "Bottom row words" (bottom-row): `zip cab van ban cob bin nap map zoom game name come some`
  - `numbers` "Numbers row" (numbers): `1234 5678 90 12345 67890 12 34 56 78 90 1024 2048 3.14 42 100`
  - `common-words` "Common words" (words): `the sun is up and the day is hot we can run to the park and sit in the sun for a bit`
  - `pangrams` "Pangrams" (mixed): `the quick brown fox jumps over the lazy dog. pack my box with five dozen liquor jugs. sphinx of black quartz judge my vow.`
  - `sentences` "Sentences" (sentences): `It was the best of times, it was the worst of times. It is a truth universally acknowledged, that a single man in possession of a good fortune, must be in want of a wife.` (source comment: Charles Dickens, *A Tale of Two Cities*; Jane Austen, *Pride and Prejudice* — both public domain via Project Gutenberg)
  Verifiable outcome: `cd frontend && deno task test` passes with the new curriculum tests.

- [x] Step 2 — Make the exercise lesson-driven. `frontend/src/lib/exercise/Exercise.svelte` takes a `lesson: Lesson` prop instead of importing `DEMO_LESSON`, and recreates the engine in an `$effect` watching `lesson.id` (resetting the snapshot to `ready`). `frontend/src/App.svelte` adds `let selectedLessonId = $state(DEFAULT_LESSON.id)`, derives the selected lesson from `LESSONS`, and passes it to `<Exercise>`. Verifiable outcome: `deno task build` succeeds; running the app (`wails3 task dev`) shows the first lesson ("Home row — f and j") and typing works as before.

- [x] Step 3 — (red) Create `store_test.go` (package `main`) using a temp-dir database path. To make the store testable, first refactor `db.go`: extract the schema/migration logic from `OpenStore` into `openStore(dbPath string) (*Store, error)`; `OpenStore` keeps resolving the executable-relative path and delegates. Tests: (a) a database pre-seeded with the v1 schema (`meta` table, `schema_version = '1'`) gains a `results` table and `schema_version` becomes `2` after `openStore`; (b) a fresh database is created at version 2 with the `results` table; (c) `RecordResult` persists a row and `RecentResults(2)` returns the two most recent rows ordered by `completed_at` descending; (d) `BestResults` returns one row per lesson id with the highest-WPM run's accuracy and `completed_at` (ties broken by latest `completed_at`), and returns nothing for a lesson with no results. Confirm the tests fail. (green) Implement in `db.go`: migration branching on the stored version (create table if absent, bump version), and the `results` table:

  ```sql
  CREATE TABLE IF NOT EXISTS results (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      lesson_id TEXT NOT NULL,
      completed_at INTEGER NOT NULL,
      accuracy_pct REAL NOT NULL,
      wpm INTEGER NOT NULL,
      error_count INTEGER NOT NULL,
      correct_count INTEGER NOT NULL,
      total_count INTEGER NOT NULL,
      elapsed_ms INTEGER NOT NULL
  );
  CREATE INDEX IF NOT EXISTS idx_results_lesson ON results (lesson_id);
  ```

  Implement `RecordResult(r ExerciseResult) error`, `BestResults() ([]LessonBest, error)`, and `RecentResults(limit int) ([]ExerciseResult, error)` on `*Store` in a new `results.go`, with types `ExerciseResult` (all table fields) and `LessonBest` (`LessonID`, `WPM`, `AccuracyPct`, `CompletedAt`). Verifiable outcome: `go test ./...` passes.

- [x] Step 4 — Expose the store to the frontend: add `RecordResult`, `BestResults`, and `RecentResults` methods on `AppService` in `appservice.go` (thin wrappers over the store), then regenerate bindings with `wails3 task generate:bindings` from the repo root. Verifiable outcome: `frontend/bindings/` contains the new methods; `cd frontend && deno task build` succeeds.

- [x] Step 5 — Record results and show the personal best on the tutor card. In `Exercise.svelte`: lazily import the binding (same pattern as `Stats.svelte`; in browser mode skip persistence entirely); when a run transitions to `finished`, record exactly one `ExerciseResult` built from `computeMetrics(snapshot)` plus `lesson.id` and `Date.now()` (guard so restart/lesson-change re-arms the guard); fetch `BestResults()` on mount and after each recorded run; in the finished state render a compact line `Best: {wpm} WPM ({accuracy}%)` under the results stats, plus a `badge badge-success` "New personal best!" when the just-recorded run's WPM is the stored best. Add prev/next lesson controls: a compact header row inside the card with `‹` / `›` buttons (disabled at the ends, calling `onSelectLesson(prevLessonId/nextLessonId)`) and a "Lessons" button that calls `onOpenLessons()`. Keep additions compact so the card height stays stable (see the fixed-height-card dependency in Context). `App.svelte` passes `onSelectLesson` (sets `selectedLessonId`) and `onOpenLessons` (sets `page = "lessons"`). Verifiable outcome: completing a lesson in the running app records a result (visible on the Stats page in Step 7 or via the devtools network/console) and the best line + badge render; prev/next switch lessons and reset the exercise.

- [x] Step 6 — Add the lesson-list page. Create `frontend/src/lib/curriculum/Lessons.svelte`: a compact, scroll-free list of all lessons (one row each: title, small category badge, right-aligned best `NN WPM / NN%` or "not attempted yet" from `BestResults()`; in browser mode omit the best column). Clicking a row calls `onSelectLesson(lesson.id)` and the parent navigates to the tutor page. Wire it in `App.svelte` (page union becomes `"tutor" | "lessons" | "stats"`, the `navigate` event guard accepts `"lessons"`). Add a "Lessons" item to the `Navigate` submenu in `main.go` emitting `app.Event.Emit("navigate", "lessons")`. Verifiable outcome: `deno task build` succeeds; in the running app the menu item, the tutor card's "Lessons" button, and row clicks all navigate correctly, and the list fits 1100×720 without scrolling.

- [x] Step 7 — Replace the Stats page stub. In `frontend/src/lib/stats/Stats.svelte`, replace the "Exercise history" stub card with a real recent-results list from `RecentResults(20)`: one row per result (date, lesson title looked up from `LESSONS` with the raw id as fallback, WPM, accuracy %); keep the graceful browser-mode fallback and an empty state ("No exercises completed yet.") when there are no rows. Verifiable outcome: after completing lessons in the running app, the Stats page lists them with correct values; a fresh database shows the empty state.

- [x] Step 8 — Update `ARCHITECTURE.md`: mention `lib/curriculum` (lesson catalog and selection) alongside `lib/exercise`, and that exercise results persist to SQLite (schema version 2, `results` table). No README update: no workflow changed.

- [x] Step 9 — Full validation (see Validation) and the manual smoke test.

## Validation

```sh
# from $PRO_PATH/machina
cd frontend && deno task test
```

Expected: all tests pass, including the new `curriculum/curriculum.test.ts` and the existing `exercise/*` and `keyboard/*` tests.

```sh
# from $PRO_PATH/machina
go test ./...
```

Expected: the new `store_test.go` tests and any existing tests pass.

```sh
# from $PRO_PATH/machina
cd frontend && deno task build
```

Expected: Vite production build completes without errors.

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Manual checks:

- The Navigate menu has a "Lessons" item; the lesson list page shows all 12 lessons grouped in canonical category order, fits without scrolling, and shows "not attempted yet" on a fresh database.
- Clicking a lesson (or prev/next on the tutor card) switches to it and the exercise resets to "Type to start".
- Completing a lesson shows the results block plus "Best: … WPM (…%)"; completing it again faster shows "New personal best!".
- The Stats page lists the completed runs with date, lesson title, WPM, and accuracy; the schema version badge shows 2.
- In a plain browser (`deno task dev` frontend only), all pages render without the backend and no persistence errors appear.

## Deviations & notes

- The bindings task is namespaced by the root `Taskfile.yml` includes: the correct invocation is `wails3 task common:generate:bindings` (plain `wails3 task generate:bindings` fails with "Task does not exist"). Same underlying task as the plan intended.
- `DEMO_LESSON` and `exercise/lesson.test.ts` were deleted during Step 1's red phase (before the type-check could pass with the new required `category` field); the curriculum tests then failed on real assertions as intended.
- The recorded `ExerciseResult` includes `id: 0` because the generated TS interface requires the field; the Go insert ignores it.
- Post-implementation feedback: the lesson text is now a fixed 3-line window (`h-30 leading-10 overflow-hidden`) that keeps the current character's line aligned to the top of the window, scrolling line-by-line as soon as a line has been typed. A two-line blank spacer (`h-20`) below the text pads the scrollable overflow so the final lines of a lesson can also align to the top (a 4-line lesson in a 3-line window otherwise has only one line of scroll range). Longer lessons previously pushed the finished-state stats past the fixed card's `overflow-hidden` edge, clipping them entirely.
- Closed 2026-11-30 at the user's request. All automated validation passed in-session (`deno task test` 51 passing, `go test ./...`, `go vet`, `deno task build`); the UI behaviors were verified interactively with the user across the feedback rounds (lesson list, prev/next, best results, scrolling, finished-state layout, close button/Escape) and via headless-Chrome screenshots. The Stats history rows and schema-version badge were the only items not explicitly re-confirmed by the user.
- Post-implementation feedback: the lessons list gained a close button (✕ in the header) and closes on Escape (`Lessons.svelte`), with `App.svelte` wiring `onClose` back to the tutor page. Note: an edit collision occurred — `Lessons.svelte` was edited concurrently outside this session and `App.svelte` ended up with a duplicated, nested `<Lessons>` block that rendered compiled code as visible page text; the block was cleaned up and the result verified by screenshot.
- Post-implementation feedback: the finished state did not fit the fixed card at all — headless-Chrome screenshots (via a temporary `?debug=finish` hook, removed afterwards) showed the stats clipped at the card border and the Restart button entirely cut off, because the finished block (~190px) far exceeded the ~48px of remaining footer space. Reworked to fit: the progress line is hidden when finished (redundant with results), the separate best line + "New personal best!" badge are replaced by a fourth **Best** stat in the stats box (value shown in `text-success` when the run sets a new best, `—` when none exists), stats are compacted (`py-1.5`, `stat-value text-xl` — note daisyUI 5 has no `stats-sm`), Restart is `btn-sm`, and the card body is `p-4 gap-3`. Verified by screenshot that stats + Restart fit with visible padding below.
- The exercise view renders target spaces as plain spaces (relying on the container's `whitespace-pre-wrap` to preserve width and provide wrap points). The original nbsp substitution (`\u00a0`) made the whole lesson one unbreakable line, clipping longer lessons (e.g. "Top row words") at the card's `overflow-hidden` edge.
- Editor diagnostics may show `Cannot find name 'Deno'` in test files and stale "Property does not exist" errors for the regenerated bindings; both are language-server artifacts — `deno task test`, `go test ./...`, `go vet ./...`, and `deno task build` all pass.

(The implementing agent appends here: what changed relative to the plan and why. Empty at planning time.)
