# Fixed-height lesson card (stop the keyboard offset jumping)

Status: done
Created: 2026-11-30

## Context

On the tutor page, the lesson card's height changes with the exercise phase: the "Type to start" hint adds a line in `ready`, neither hint nor stats render in `running`, and the results stats block plus Restart button appear in `finished`. Because the tutor column in `frontend/src/App.svelte` (`flex flex-1 flex-col items-center justify-center gap-8 overflow-hidden`) vertically centers the card + keyboard group, every phase change re-centers the group and the on-screen keyboard shifts up/down. The user wants the lesson box at a fixed height so the keyboard offset never changes.

Files involved:

- `frontend/src/lib/exercise/Exercise.svelte` — the only file changed by this plan.
- `frontend/src/App.svelte` — read-only context: the tutor column layout described above.
- `frontend/src/lib/keyboard/Keyboard.svelte` — read-only context: the keyboard SVG is a fixed aspect ratio (`max-width: 100%; height: auto`), so at the fixed window width it always renders the same height.

Why a fixed card height fully solves the problem: the app window is fixed-size (1100×720, see `ARCHITECTURE.md` / `main.go`), `main` has `p-8` (64px total), the macOS draggable spacer is `h-12.5` (50px), the column `gap-8` is 32px, and the keyboard SVG is 5 rows × 48u + 16px padding = 256px tall rendered 1:1. So the vertical space available to the card is constant: 720 − 64 − 50 − 32 − 256 = 318px on macOS, 368px on other platforms. If the card's height is constant, the keyboard's position is constant.

### Design decision: fill the available space instead of a hardcoded pixel height

Give the card `flex-1 min-h-0 overflow-hidden` so it stretches to exactly the space above the keyboard inside the tutor column. The card height is then constant by construction — no magic pixel value — and it self-adapts if the keyboard geometry, spacer, or padding ever change. Rejected alternative: a hardcoded height (e.g. `h-80`) on the card — it works today but is a magic number that must be retuned whenever any sibling content changes, and silently clips or jumps again when it drifts out of sync. With `flex-1`, `justify-center` on the column becomes inert on the tutor page (no free space left), so the card sits at the top of the content area and the keyboard anchors to the bottom; this is the intended stable layout and matches the window being sized to fit lesson + keyboard without scrolling.

### daisyUI detail that must be handled

In daisyUI 5.7.17 (`frontend/node_modules/daisyui/components/card.css`), `.card-body p { flex-grow: 1 }`. The progress line is a `<p>` and a direct child of `card-body`, so it would grow and compete with the reserved footer area for free space, pushing the hint/stats down unpredictably. The progress `<p>` must opt out with `grow-0`.

### Footer slot

Wrap the phase-conditional content (the `ready` hint, and the `finished` stats + Restart button — currently two separate `{#if}` blocks) in one footer `<div>` that is `flex-1` and centers its content. The slot's height is whatever remains of the fixed card, so it is identical in every phase; the hint and the stats block appear centered in the same reserved region instead of changing the card's height.

### Why no red/green TDD steps

This is a pure layout change with no logic: no new or modified TypeScript functions, only markup/classes in one `.svelte` file. The project's test setup (`deno task test`) is pure-Deno unit tests with no DOM or component rendering, so there is nothing meaningful to assert in a failing test first. Per the plan-feature skill, test-first steps are omitted here; validation is the production build plus a manual smoke test.

## Constraints

- Only `frontend/src/lib/exercise/Exercise.svelte` may change. Do not touch `App.svelte`, `Keyboard.svelte`, the Go backend, or bindings.
- No new dependencies; use Tailwind/daisyUI utility classes only, consistent with the existing markup.
- All existing content and behavior stays: lesson title, per-character target rendering, progress line, "Type to start" hint, stats block (Accuracy %, WPM, Errors), Restart button, and the `keydown` handling.
- The card must fit its column at 1100×720 on macOS (the tightest case, ~318px) with the finished state fully visible — the keyboard must remain fully visible at all times. If the finished state is tight, tighten internal spacing (e.g. card-body `gap-4` → `gap-3`, or `stats-sm`); never let the card exceed the column, since `overflow-hidden` would clip and could push the keyboard out of view.
- Do not add a fixed height to the lesson-text area: the fixed card plus the `flex-1` footer slot already absorbs text reflow (e.g. future multi-line lessons) so the keyboard stays put. Clipping only if a lesson's total content exceeds the card — a future concern, out of scope.
- No README workflow-list update needed: this change adds/removes/changes no workflow.

## Plan

- [x] Step 1 — In `frontend/src/lib/exercise/Exercise.svelte`, make the card fixed-height and reserve the phase-content area. Concretely: (a) on the root `.card` div, add `flex-1 min-h-0 overflow-hidden` alongside the existing `card w-full max-w-3xl bg-base-100 shadow-xl`; (b) on the progress `<p>` (`{snapshot.index} / {snapshot.target.length}`), add `grow-0` so daisyUI's `.card-body p { flex-grow: 1 }` does not steal footer space; (c) replace the two separate `{#if snapshot.phase === "ready"}` and `{#if snapshot.phase === "finished"}` blocks with a single footer slot `<div class="flex flex-1 flex-col items-center justify-center gap-4">` containing `{#if snapshot.phase === "ready"}` hint `{:else if snapshot.phase === "finished"}` stats + Restart `{/if}`, keeping the existing inner markup unchanged. Do not change the `<script>` block. Verifiable outcome: `cd frontend && deno task build` succeeds.

- [x] Step 2 — Tune the fixed layout so the finished state fits at 1100×720 on macOS. Run the app (`wails3 task dev` from the repo root), complete the demo lesson, and check the results stats block and Restart button are fully visible with no clipping. If they clip, in this order: reduce the `card-body` gap from `gap-4` to `gap-3` (saves ~12px), then add `stats-sm` to the stats block. Re-verify after each adjustment. Verifiable outcome: all three phases render fully, nothing clipped, keyboard fully visible.

- [x] Step 3 — Verify the jump is gone. With the app running, transition through all three phases (launch → type first char → complete the lesson → Restart) and confirm the on-screen keyboard does not move at any transition. Optionally confirm via devtools (dev builds have the "Open Developer Tools" menu item) that the card's bounding-box height is identical in `ready`, `running`, and `finished`. Verifiable outcome: keyboard position is visually identical across phases; card height constant.

## Validation

```sh
# from $PRO_PATH/machina
cd frontend && deno task test
```

Expected: all existing tests still pass (no logic changed).

```sh
# from $PRO_PATH/machina
cd frontend && deno task build
```

Expected: Vite production build completes without errors (validates the `.svelte` changes compile).

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Manual checks:

- The lesson card occupies a constant height from launch through finish; the on-screen keyboard does not shift when the "Type to start" hint appears or disappears, when typing starts, or when the results stats block and Restart button appear.
- The finished state (stats + Restart) is fully visible at 1100×720 on macOS with nothing clipped and the keyboard fully visible.
- Restart returns to `ready` and the layout does not move.
- The Stats page still renders as before (the shared column layout was not modified).

## Deviations & notes

Implemented in commit b6b4c32 and verified by the user. Later specs built on top of this card, so the final markup differs slightly from the plan as written:

- The progress line (`{snapshot.index} / {snapshot.target.length}`) is hidden in the `finished` phase (`{#if snapshot.phase !== "finished"}`) instead of always rendering; it keeps `grow-0` as planned.
- The stats block gained a fourth "Best" stat (from the lesson-catalog spec) and uses `stats-vertical sm:stats-horizontal` with `py-1.5` per stat to fit the fixed card.
- The card header now holds lesson prev/next buttons and a Lessons button (lesson-catalog spec); internal spacing was tightened to `card-body gap-3 p-4`.
- The footer slot uses `gap-3` rather than the plan's `gap-4`.
