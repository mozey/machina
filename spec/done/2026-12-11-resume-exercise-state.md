# Resume in-progress exercise state across app restarts

Status: done
Created: 2026-12-11

## Context

The app already reopens on the last page with the last selected lesson (`spec/done/2026-11-30-remember-ui-state.md`, settings table schema v3), but the exercise itself always starts fresh: `Exercise.svelte` rebuilds the engine from `lesson.text` on mount and on every lesson change. The user wants the typed progress restored too — which characters were typed, including the incorrect ones — so quitting and relaunching mid-lesson continues the run where it stopped.

Relevant files: `frontend/src/lib/exercise/engine.ts` (pure engine, holds `typed: TypedChar[]`), `frontend/src/lib/exercise/Exercise.svelte` (owns the engine, lazily loads the Wails binding), `frontend/src/lib/exercise/metrics.ts` (recomputes metrics from the snapshot), `frontend/src/App.svelte` (restores `page`/`lesson_id` from settings and passes `lesson` down), `settings.go`/`appservice.go` (generic TEXT key/value settings store, already exposed to the frontend).

### Scope decisions and rejected alternatives

1. **Storage: one more key in the existing `settings` table — no Go changes.** Key `exercise_state`, value JSON `{"lessonId":"…","typed":[{"char":"f","correct":true},…]}`. Rejected: a new table/columns — the settings store already holds arbitrary TEXT and needs no migration or binding regeneration. Rejected: `localStorage` — contradicts the SQLite-only architecture (decision recorded in the prior plan).
2. **Single slot, not per-lesson history.** The slot is overwritten as the user types in whichever lesson is selected. On restart `App.svelte` restores `lesson_id` anyway, so the slot's `lessonId` matches in the normal case. Rejected: per-lesson keys (`exercise_state:<id>`) — unrequested scope growth and unbounded rows.
3. **Only unfinished runs resume.** Validation on restore requires `0 < typed.length < lesson.text.length`. A finished run's saved state (length = target length) is therefore never restored, which also prevents the finished-run `$effect` from re-recording a duplicate result after relaunch. An empty `typed` array is treated as "no state", which is how a clicked Restart cancels the saved progress without needing a delete API (`SetSetting` is upsert-only).
4. **The timer does not survive the restart.** `startTime`/`endTime` are not persisted; a resumed run starts in `running` phase with `startTime = null`, and timing begins on the first keystroke after resume. Rejected: persisting `startTime` — the wall-clock time spent with the app closed would destroy the WPM/accuracy metrics of the resumed run. Elapsed time (and WPM) of the resumed run therefore counts only post-resume typing; the pre-restart portion is not billed. Completed runs are already recorded in `results`, so nothing is lost.
5. **Errors are preserved exactly** — `TypedChar.correct` is stored per character; no forgiveness on restore.
6. **Persist as state changes, debounced; never on quit.** A 500 ms trailing debounce writes `exercise_state` after typing bursts; this follows the prior plan's explicit decision ("Wails quit ordering is not something to depend on when every change can be persisted cheaply as it happens"). Trade-off: up to ~500 ms of typing can be lost if the app quits immediately after a keystroke — acceptable.
7. **Restore wiring: App parses, Exercise applies.** `App.svelte` already fetches all settings on mount; it parses `exercise_state` (validated against the lesson catalog) and passes the result down as a prop. `Exercise.svelte` applies it once (a `consumed` flag guards against resurrecting cleared/finished state after in-session lesson switches or restarts). Rejected: Exercise calling `GetSettings` itself — a duplicate DB read plus an async race with the component's lesson-rebuild effect.
8. **Invalid stored values fall back safely** (same philosophy as `restorePage`/`restoreLessonId`): unparseable JSON, unknown `lessonId`, wrong-shaped entries, or out-of-range length all discard the state and start fresh. If a lesson's text ever changes (future custom lessons), a length mismatch simply starts that lesson fresh — harmless.

## Constraints

- Frontend-only change: no Go code, no schema migration, no binding regeneration.
- No new runtime dependencies; Deno + Vite toolchain (see README for non-standard workflows).
- Backend bindings stay lazily imported; in browser mode (`backend` null, `GetSettings` throws) the app degrades to no-persistence with no errors.
- The engine stays pure and framework-agnostic; restore support is an optional parameter, not a Wails-aware code path.
- Follow red/green TDD: failing tests first for the engine and the new persist module.
- Do not stage files or create git commits.
- No README update: no workflow changes. `ARCHITECTURE.md` gets a one-line update (Step 4).

## Plan

- [x] Step 1 — (red) Extend `frontend/src/lib/exercise/engine.test.ts`: (a) `createExercise(target, now, { typed })` with a partial typed array (mix of correct and incorrect entries) yields a snapshot with `phase === "running"`, the typed array preserved verbatim, `index === typed.length`, `startTime === null`, `endTime === null`; (b) the first `insert` after restore sets `startTime` (and it is the injected `now` value), proving the timer starts on post-resume typing; (c) typing the remaining characters finishes the run and sets `endTime`; (d) `backspace` after restore pops the last entry; (e) `reset()` after restore returns to the pristine ready state; (f) `createExercise` throws when `initial.typed.length >= target.length`. Run the tests and confirm they fail. (green) In `frontend/src/lib/exercise/engine.ts`: add an optional third parameter `initial?: { typed: readonly TypedChar[] }` to `createExercise`; when provided, seed `typed` from it, set `phase` to `"running"` when non-empty (else `"ready"`), leave `startTime`/`endTime` null, and throw when `initial.typed.length >= target.length` (same style as the existing empty-target throw). Change `insert` so `startTime` is set whenever it is still null (this preserves the existing ready→running behavior and covers the resumed run). Verifiable outcome: `cd frontend && deno task test` passes.

- [x] Step 2 — (red) Create `frontend/src/lib/exercise/persist.test.ts` covering the pure serialize/parse helpers: `serializeExerciseState(lessonId, snapshot)` always returns a JSON string containing `lessonId` and the typed array (including empty typed — that is how Restart cancels the slot), and it round-trips through `parseExerciseState`. `parseExerciseState(value, lessons)` returns `null` for: `undefined`, unparseable JSON, a `lessonId` not present in the passed catalog, an empty `typed` array, `typed.length >= lesson.text.length`, and malformed entries (non-string `char`, non-boolean `correct`, non-array `typed`); it returns `{ lessonId, typed }` for a valid partial state. Confirm the tests fail (module does not exist). (green) Implement `frontend/src/lib/exercise/persist.ts` with those two functions and the exported `PersistedExerciseState` type (`lessonId: string; typed: TypedChar[]`). Verifiable outcome: `cd frontend && deno task test` passes.

- [x] Step 3 — Wire restore and persist into the UI. In `frontend/src/App.svelte`: inside the existing restore block (after `GetSettings()`), parse the saved state with `parseExerciseState(settings["exercise_state"], LESSONS)` into a `$state` variable (null in browser mode / first run), and pass it to `<Exercise>` as a `savedState` prop. In `frontend/src/lib/exercise/Exercise.svelte`: accept the optional `savedState` prop; add a `$effect` that, when `savedState` is non-null, `savedState.lessonId === lesson.id`, and the saved state has not yet been consumed (a local `consumed` flag), rebuilds the engine with `createExercise(lesson.text, Date.now, { typed: savedState.typed })`, calls `refresh()`, and sets the flag — this single effect covers every mount/restore ordering because it re-runs when the prop arrives or `lesson.id` changes. Add a second `$effect` watching the snapshot: cancel any pending timer, then schedule a debounced (500 ms) fire-and-forget `SetSetting("exercise_state", serializeExerciseState(lesson.id, snapshot))` with errors swallowed (matching the app's other binding calls); the effect cleanup clears the timer so lesson switches and unmounts do not write a stale lesson's state. Verifiable outcome: `cd frontend && deno task build` succeeds; typing then relaunching the app restores the progress.

- [x] Step 4 — Update `ARCHITECTURE.md`: in the SQLite section, extend the schema-v3 sentence to say the `settings` table also holds the in-progress exercise state (`exercise_state`: the typed characters, including errors, of the selected lesson's unfinished run) so a restarted app resumes mid-run; note the timer deliberately restarts on the first post-resume keystroke.

- [x] Step 5 — Full validation (see Validation) plus the manual smoke test.

## Validation

```sh
# from $PRO_PATH/machina
cd frontend && deno task test
```

Expected: all tests pass (existing 51+ plus the new engine and persist tests).

```sh
# from $PRO_PATH/machina
cd frontend && deno task build
```

Expected: Vite production build completes without errors.

```sh
# from $PRO_PATH/machina
go test ./...
```

Expected: unchanged and passing (no Go changes; run as a regression check).

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Manual checks:

- Select a lesson, type ~10 characters including a few deliberate mistakes, wait a second (debounce), quit, relaunch: the tutor page opens on that lesson with the same progress — cursor at the same index, wrong characters still highlighted as errors, no "Type to start" prompt — and the first keystroke starts the timer fresh (WPM reflects post-resume typing only).
- Finish a run, quit, relaunch: the exercise starts fresh (a finished run never resumes, and no duplicate result is recorded — check the Stats page run count).
- Type some characters, click Restart, quit, relaunch: the exercise starts fresh.
- Type in lesson A, switch to lesson B, quit, relaunch: lesson B opens fresh (the saved slot belongs to A).
- Open the Stats page, quit, relaunch: still opens on Stats (existing behavior unaffected).
- Browser mode (`cd frontend && deno task dev` in a plain browser): typing works, no console errors, nothing persisted.

## Deviations & notes

- No functional deviations from the plan. Implementation notes: the `consumed` guard in `Exercise.svelte` is a `$state(false)` variable rather than a plain one, so Svelte 5 does not emit a `non_reactive_update` warning (behavior is identical — the restore effect runs once per matching saved state). The persist effect captures the loaded `backend` binding in a local before scheduling the debounced write, which keeps TypeScript narrowing simple inside the timer callback.
- Automated validation run: `deno task test` (71 passed, was 57 before this change), `deno task build` (clean; the `state_referenced_locally` warning on `Exercise.svelte` line 30 is pre-existing), and `go test ./...` (passing, unchanged). The `wails3 task dev` manual smoke test was not run by the implementing agent (long-running GUI app); the user ran it afterwards and confirmed resume-across-restart works as specified.
