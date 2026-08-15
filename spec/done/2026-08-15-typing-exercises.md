# Typing exercises (minimal exercise loop)

Status: done
Created: 2026-08-15

## Context

Machina is a cross-platform typing tutor inspired by Stamina's *alternative
finger positioning* method (see `ARCHITECTURE.md` and `README.md`). The app is a
Go + Wails v3 backend with a Svelte 5 + TypeScript frontend, styled with
Tailwind CSS + daisyUI, and compiled with Deno + esbuild (no Node.js or npm).

A completed feature already provides an on-screen keyboard
(`frontend/src/lib/keyboard/`) that renders the physical ANSI layout, highlights
the pressed physical key from `KeyboardEvent.code`, and attaches a per-key
`hand`/`finger` assignment (see `frontend/src/lib/keyboard/layout.ts`). That
plan's Context explicitly notes the finger assignment is "consumed by the
exercise UI in a later feature" — this feature is that next step, but only the
minimal exercise loop, not per-finger analytics.

This feature delivers the smallest real exercise loop: show one hard-coded demo
lesson, let the user type it, and display the three requested results — accuracy
%, WPM, and error count. Persistence and a real curriculum are explicitly out of
scope but are sketched below so the implementer doesn't have to re-derive them
later.

### Scope decisions (from the user)

1. **Minimal exercise loop only.** Present target text → type → show results →
   restart. No lesson list, progression, or unlock logic.
2. **Single demo lesson**, but structure the lesson data type so a curriculum
   can grow behind it without rework.
3. **No persistence in this feature.** Results are in-memory and discarded on
   restart. (Future note below.)
4. **Metrics are in scope** and must be displayed: accuracy %, WPM, error count.
   (Future note below lists more metrics.)
5. **No curriculum** in this feature. (Future note below.)

### Key design decisions and rejected alternatives

#### Character matching uses `event.key`, physical highlight uses `event.code`

The on-screen keyboard is correctly keyed on `KeyboardEvent.code` (physical key
identity), and must stay that way. The exercise, however, compares *characters*,
so it must consume the logical character the user intended to type. That is
`KeyboardEvent.key`, which already reflects Shift (e.g. `"A"` vs `"a"`). The two
signals are both needed and both live on the same keydown event; they do not
conflict. Rejected: deriving the intended character from `event.code` — that
breaks on any non-QWERTY logical layout and when Shift is held.

#### Drive input from `keydown` + `event.key`, not a hidden textarea

Rejected a hidden `<input>`/`<textarea>` + `beforeinput`/`input` diffing. It is
more robust for IME/dead keys and paste, but it is significantly more code and
the v1 lesson is plain ASCII. `keydown` + `event.key` keeps the exercise
consistent with the existing keyboard (also keydown-driven) and is trivial to
unit test. Consequence: dead keys, IME, and composed characters are not handled
in v1 (see future note).

#### Exercise engine is a pure, framework-agnostic module

The engine lives in plain TypeScript with no Svelte/Deno globals except
`Date.now`, injected for testability. The `.svelte` component is a thin view, the
same pattern already used by `frontend/src/lib/keyboard/`. This lets all core
logic be unit-tested with `deno test`.

#### Linear, forward typing with revertible backspace

The engine keeps an array of typed characters, one per target index, each marked
correct/incorrect. Every character insertion advances the cursor (the classic
tutor model: keep typing, errors shown in red). Backspace pops the last entry, so
a corrected character is fully forgiven (its correct/error contribution is
removed). Metrics are recomputed from the array, never maintained incrementally,
which is what makes backspace clean. Rejected: block-on-error (must type the
right char to advance) — friendlier for a *test* than a *tutor*, and adds a
"stuck" state that needs extra UI.

### Future reference (do not implement here)

#### Curriculum structure

A future curriculum is an ordered list of lessons. Extend the `Lesson` type with
`order`, `prerequisites` (lesson ids), `category` (e.g. `"home-row"`,
`"top-row"`, `"bottom-row"`, `"numbers"`, `"mixed"`, `"words"`, `"sentences"`),
and optionally `fingerFocus` (a list of `Finger` values from
`frontend/src/lib/keyboard/layout.ts`) for targeted drills. Keep the engine
consuming only `lesson.text` so it is agnostic to the rest. The lesson-selection
UI (list, next/previous, unlock-on-complete, per-lesson best result) is a
separate feature.

#### Persistence

Results are in-memory in v1. A future feature persists each completed exercise
to SQLite by: (a) bumping `schema_version` and adding a migration in `db.go`
(currently only a `meta` table exists, `schema_version = 1`); (b) adding a
`results` table (`id`, `lesson_id`, `completed_at`, `accuracy_pct`, `wpm`,
`error_count`, `correct_count`, `total_count`, `elapsed_ms`); (c) adding an
`AppService` method (see `appservice.go`); and (d) regenerating frontend bindings
with the existing `generate:bindings` task in `build/Taskfile.yml`
(`wails3 generate bindings -clean=true -ts -i`), then calling the binding from
the finish handler. `App.svelte` already lazy-imports the binding, so the same
pattern applies.

#### Additional metrics

v1 computes net WPM. Future metrics: gross WPM (no error subtraction), raw speed
(keystrokes/minute), consistency, per-finger and per-key error rates (directly
leveraging the `hand`/`finger` assignment in `frontend/src/lib/keyboard/layout.ts`
— this is where the alternative-finger-positioning method pays off), slow-down /
WPM-over-time graph, and per-lesson history. Per-finger error rate should be
prioritized as it is the core of the teaching method.

#### Input robustness

`event.key.length === 1` is the printable-character heuristic, so dead keys, IME,
and composed characters are ignored. If a future lesson needs them, switch the
input layer to a real textarea + `beforeinput` while keeping the engine's
`insert(char)` / `backspace()` contract unchanged.

## Constraints

- No runtime third-party dependencies. Exercise logic is plain TypeScript.
- No Node.js or npm. All tooling is Deno + esbuild.
- Character matching uses `KeyboardEvent.key`; the keyboard's highlighting must
  remain keyed on `KeyboardEvent.code`.
- Engine, input mapping, and metrics are pure, framework-agnostic modules that
  unit-test under `deno test`. `Date.now` is injected, not called globally.
- The lesson text must be non-empty; `createExercise` rejects an empty target.
- Demo lesson is hard-coded data; do not add a lesson list or backend call.
- Do not modify the Go backend or regenerate bindings in this feature.

## Plan

- [x] Step 1 — Define the lesson model and demo lesson in
  `frontend/src/lib/exercise/lesson.ts`. Export a `Lesson` interface with at
  least `id: string`, `title: string`, `text: string`, and a `DEMO_LESSON`
  constant with `id: "demo"`, `title: "Demo lesson"`, and
  `text: "the quick brown fox jumps over the lazy dog"`. Add
  `frontend/src/lib/exercise/lesson.test.ts` asserting the demo lesson has a
  non-empty `id`, `title`, and `text`, and that `text.length > 0`.

- [x] Step 2 — Add the input mapping in
  `frontend/src/lib/exercise/input.ts`. Export a discriminated union
  `InputAction = { type: "insert"; char: string } | { type: "backspace" } |
  { type: "ignore" }` and a pure function
  `keyEventToAction(key: string, repeat: boolean): InputAction` with this exact
  logic: if `repeat` return `ignore`; if `key === "Backspace"` return
  `backspace`; if `key.length === 1` return `insert` with `char: key`; otherwise
  `ignore`. Add `frontend/src/lib/exercise/input.test.ts` covering: a lowercase
  letter, an uppercase letter, a space, a digit, `"Backspace"`, a repeat flag,
  and a named key (`"Shift"`) all map correctly.

- [x] Step 3 — Add the exercise engine in
  `frontend/src/lib/exercise/engine.ts`. Define
  `type ExercisePhase = "ready" | "running" | "finished"`, a `TypedChar` type
  (`{ char: string; correct: boolean }`), an `ExerciseSnapshot` type (phase,
  target, typed array, index, startTime/endTime as `number | null`), and
  `createExercise(target: string, now: () => number = Date.now)`. Behavior:
  `insert(char)` ignores when finished; on first insert when ready sets
  `startTime = now()` and phase to `running`; pushes
  `{ char, correct: char === target[typed.length] }`; transitions to `finished`
  (setting `endTime = now()`) when `typed.length === target.length`.
  `backspace()` ignores when finished or when `typed` is empty, otherwise pops
  the last entry. `reset()` returns to `ready` with empty typed and null times.
  Throw on an empty `target` at construction. Add
  `frontend/src/lib/exercise/engine.test.ts` using an injected fake clock to
  cover: ready→running→finished transition, correct/incorrect marking, finish
  after `target.length` insertions, backspace reverts, backspace is a no-op when
  empty/finished, reset restores ready, and empty target throws.

- [x] Step 4 — Add metrics in `frontend/src/lib/exercise/metrics.ts`. Export
  `computeMetrics(snapshot: ExerciseSnapshot)` returning `correctCount`,
  `errorCount`, `totalCount`, `accuracyPct`, `wpm`, and `elapsedMs` computed as:
  `correctCount`/`errorCount` from the typed array; `accuracyPct =
  totalCount === 0 ? 100 : round1(correctCount / totalCount * 100)`;
  `elapsedMs = startTime && endTime ? endTime - startTime : 0`; and net
  `wpm = minutes <= 0 ? 0 : max(0, round((correctCount - errorCount) / 5 /
  minutes))` with `minutes = elapsedMs / 60000` (5 chars = 1 word; net WPM
  subtracts errors). Add `frontend/src/lib/exercise/metrics.test.ts` with known
  typed arrays and fixed start/end times asserting accuracy (including the
  empty/zero cases), error count, and WPM values.

- [x] Step 5 — Add the view in
  `frontend/src/lib/exercise/Exercise.svelte`. It imports `DEMO_LESSON`,
  `createExercise`, `computeMetrics`, and `keyEventToAction`. Create the engine
  from `DEMO_LESSON.text`, keep a Svelte-reactive `$state` snapshot, and bind
  `keydown` on `window` via `$effect`: map the event with `keyEventToAction`,
  call `insert`/`backspace`, call `event.preventDefault()` for handled
  `insert`/`backspace` actions, and refresh the snapshot. Render: the lesson
  title; the target text as one `<span>` per character with `white-space:
  pre-wrap` on the container so spaces occupy visible width, styled by state
  (correct, incorrect, current, pending — current styled distinctly, e.g. an
  underline or background); a progress line `{index} / {target.length}`; a
  "Type to start" hint while `ready`; and when `finished`, a results block
  showing **Accuracy %, WPM, and Error count** from `computeMetrics`, plus a
  Restart button that calls `reset()`. Keep styling Tailwind/daisyUI-idiomatic
  and consistent with the existing UI.

- [x] Step 6 — Wire the component into `frontend/src/App.svelte`. Import
  `Exercise` and render `<Exercise />` between the existing backend card and
  `<Keyboard />`. Do not remove the existing backend card or keyboard.

- [x] Step 7 — Manual smoke test in the running app (see Validation).

## Validation

```sh
# from $PRO_PATH/machina
cd frontend && deno task test
```

Expected: all tests pass, including the existing `frontend/src/lib/keyboard/*`
tests and the new `frontend/src/lib/exercise/*` tests.

```sh
# from $PRO_PATH/machina
cd frontend && deno task build
```

Expected: Vite production build completes without errors (validates the
`.svelte` component compiles).

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Expected: the native window opens; the demo lesson title and target text appear
above the on-screen keyboard.

Manual checks (Step 7):

- Typing a character advances the "current" highlight to the next target
  character; correct characters render as correct, a wrong character renders as
  incorrect (red), and the corresponding physical key still lights up in the
  keyboard below.
- When the current target character is a space, the highlight is still visible
  (space occupies width).
- Backspace moves the current highlight back one character and does not crash.
- Completing all `target.length` characters shows a results block with Accuracy
  %, WPM, and Error count; typing the whole demo text correctly yields
  accuracy 100%, error count 0, and WPM > 0.
- Restart returns to the `ready` state and clears the results.

## Deviations & notes

No deviations from the plan contract. Implemented as specified.

Notes:
- `deno task test` passes (41 tests).
- `deno task build` passes (Vite production build, `.svelte` compiles).
- `wails3 task dev` smoke test (Step 7) run manually by the user: the demo
  lesson title and target text render above the keyboard, typing/highlighting,
  backspace, the results block, and restart all behaved as expected.
