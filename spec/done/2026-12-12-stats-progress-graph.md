# Stats progress graph (WPM + accuracy over time)

Status: done
Created: 2026-12-12

## Context

The user wants to track typing progress over time and see it plotted on a graph. Every completed exercise run is already persisted to the `results` table (WPM, accuracy %, errors, timestamps — see `results.go`), and a Stats page already exists (`frontend/src/lib/stats/Stats.svelte`, reachable from the app's Navigate menu) showing the schema version and a table of the last 20 runs. What's missing is (a) a discoverable **Stats button on the tutor page** — today the Stats page is only reachable via the native app menu — and (b) a **graph** of WPM and accuracy over time on the Stats page.

Relevant files: `frontend/src/App.svelte` (page switching, `Page = "tutor" | "lessons" | "stats"`, renders `Stats` with no props), `frontend/src/lib/stats/Stats.svelte` (current Stats page: schema-version card + recent-results table, fetches `AppService.RecentResults(20)`), `frontend/src/lib/exercise/Exercise.svelte` (tutor page; its card header holds the Lessons button pattern), `frontend/src/lib/curriculum/Lessons.svelte` (the ✕ close-button pattern in the card header), `frontend/src/lib/curriculum/lessons.ts` (`LESSONS` catalog; `Stats.svelte` already maps lesson ids to titles via a local `lessonTitle()` helper), `results.go` (`ExerciseResult` — the generated binding model mirrors it with camelCase JSON names: `id`, `lessonId`, `completedAt`, `accuracyPct`, `wpm`, `errorCount`, `correctCount`, `totalCount`, `elapsedMs`), `main.go` (fixed-size window, 1100×780).

### Design decisions (agreed with the user)

- **Graph scope: every completed run plotted chronologically** (x = run time, one point per run), with a **lesson filter dropdown** defaulting to "All lessons". Rejected: per-lesson-only graph (forces a pick before anything is shown) and best-run-per-day aggregation (smoother, but hides variance — variance is informative for a tutor).
- **Dual y-axes**: WPM on the left axis, auto-scaled from 0 to a rounded ceiling above the data max; accuracy on the right axis, fixed 0–100%. Rejected: single shared axis (WPM regularly exceeds 100, accuracy is capped at 100 — a shared scale distorts one of the two).
- **Hand-rolled SVG chart** with the geometry (scales, paths, ticks) in a pure, framework-free TS module, unit-tested like `lib/exercise/metrics.ts` and `lib/keyboard/fingers.ts`. Rejected: Chart.js or another chart library — a new dependency for one small chart, and its internals aren't unit-testable in the project's style.
- **Crosshair on hover**: a vertical line at the mouse x and a horizontal line at the mouse y (full plot width/height, following the mouse), with the nearest data point highlighted (dot on both series) and a tooltip showing date, lesson title, WPM, and accuracy. `mouseleave` hides all three.
- **Data source: reuse `AppService.RecentResults(200)`** — the dataset is tiny and local; the table keeps showing the most recent 20 of the fetched set, the graph uses all of it (after the lesson filter). Rejected: adding a new Go binding (`AllResults`) — unnecessary until 200 runs is a real limit; can be revisited later. No Go/backend changes in this feature.
- **Stats button placement: bottom-right corner of the tutor page** (user's choice), rendered by `App.svelte` as an absolutely positioned button inside `<main>` (which needs `relative`), shown only when `page === "tutor"` — matching the Lessons button, which also exists only on the tutor page. The method picker row is centered, so the corner is free.
- **Stats page gets a ✕ close button** in its card header (same pattern as `Lessons.svelte`), calling a new `onClose` prop; today the only way back is the app menu. The page keeps the schema-version card and the history table, with the graph card added above the table.

## Constraints

- No new frontend dependencies; styling uses the existing Tailwind + daisyUI plugins (daisyUI color tokens like `text-success`, `bg-base-100` for the chart colors so the graph follows the theme).
- Svelte 5 runes style matching the codebase (`$props`, `$state`, `$derived`, `$effect`); the chart geometry module stays framework-free (no Svelte imports).
- Browser mode (`cd frontend && deno task dev`, no Wails runtime) must keep working: the lazy backend import and its failure fallback in `Stats.svelte` stay as-is; with no backend the page shows the empty state (no graph points, table shows "No exercises completed yet.").
- The window is fixed-size 1100×780 (usable height 730px on macOS due to the 50px hidden-inset title band). The Stats page must fit without scrolling or clipping: keep cards compact (the graph card around 300–350px tall, table limited to the recent 20 rows it already shows).
- Do not modify the Go backend or regenerate bindings for schema reasons — `RecentResults` already exists; the generated `frontend/bindings/` tree is produced by the Wails toolchain at build time and is not committed.
- The Wails `navigate` menu events (`tutor` / `lessons` / `stats`) must keep working unchanged.
- The bottom-right Stats button must not intercept keystrokes meant for the exercise (it's a plain button; the exercise's window-level keydown listener ignores non-typing keys already) and must not overlap the centered keyboard/picker column at 1100×780.

## Plan

- [x] Step 1 — Red: create `frontend/src/lib/stats/chart.test.ts` with failing tests for a pure module `frontend/src/lib/stats/chart.ts` (to be created in Step 2). The module's API: `computeChartGeometry(results: ChartResult[], width: number, height: number, margin?: Margin): ChartGeometry | null` where `ChartResult` is a structural subset of the binding model (`{ completedAt: number; wpm: number; accuracyPct: number; lessonId: string }`), `Margin` defaults to `{ top: 10, right: 40, bottom: 24, left: 40 }` (extra right space for the accuracy axis labels), and `ChartGeometry` is `{ xScale, yWpm, yAcc, wpmPath, accPath, xTicks, wpmTicks, accTicks, points }` — `xScale(t: number): number`, `yWpm(v: number): number`, `yAcc(v: number): number` mapping data values to pixel coordinates inside the margined plot area; `wpmPath`/`accPath` are SVG polyline `points` strings ("x1,y1 x2,y2 …") in result order; `xTicks`/`wpmTicks`/`accTicks` are `{ value: number; px: number; label: string }` axis ticks; `points` is `{ x: number; yWpm: number; yAcc: number; result: ChartResult }` per input result. Also `nearestPoint(geometry: ChartGeometry, pxX: number): Point | null` returning the point with the smallest `|pxX − point.x|`. Test cases: (a) `null` for an empty result list and for a list of length 0 after filtering; (b) a single result renders one point centered on the x axis (xScale of its time = plot-area center) with degenerate paths; (c) scaling: with results spanning wpm 20–80, `yWpm(0)` = plot-area bottom, `yWpm(80)` = plot-area top, and the wpm domain is always anchored at 0; accuracy is fixed: `yAcc(0)` = bottom, `yAcc(100)` = top regardless of data; (d) monotonicity: a later `completedAt` never maps to a smaller x than an earlier one; (e) paths contain one coordinate pair per result, in input order, with coordinates inside the plot area; (f) ticks: wpm ticks are "nice" round numbers within [0, max], accuracy ticks include 0 and 100, x ticks have non-empty labels (date/time strings); (g) `nearestPoint` returns the closest point and `null` on an empty geometry. Run `cd frontend && deno task test` — the new tests must fail (module doesn't exist).
- [x] Step 2 — Green: create `frontend/src/lib/stats/chart.ts` implementing the API above. Details: x domain is `[minTime, maxTime]` padded symmetrically by ~5% (a single point or a flat domain centers the point); wpm domain is `[0, niceCeil(maxWpm)]` where `niceCeil` rounds up to a sensible step (e.g. multiples of 10 or 25); accuracy domain is fixed `[0, 100]`; ticks use a shared nice-step helper (~4–6 ticks per axis); x tick labels format via `new Date(t).toLocaleDateString()` (or `toLocaleString()` when all points fall on one day). Run the tests — all pass.
- [x] Step 3 — Create `frontend/src/lib/stats/ProgressChart.svelte`: props `results: ChartResult[]` and `lessonTitle: (id: string) => string`. Renders an SVG (`viewBox` computed from a fixed logical size, e.g. 640×320, `class="w-full"`) with: axis lines and tick labels for all three axes (left = WPM, right = accuracy %, bottom = time), one polyline per series (WPM in `text-success`-ish stroke, accuracy in `text-primary`-ish stroke — use `stroke="currentColor"` inside wrappers with those Tailwind text classes so daisyUI theming applies), a small legend above the chart, and a dot per data point. Hover behavior: `mousemove` on the SVG converts the mouse position to viewBox coordinates (use `svg.getBoundingClientRect()` and scale), stores `hoverX`/`hoverY` in `$state`; renders a vertical line at `hoverX` (full plot height) and a horizontal line at `hoverY` (full plot width) — the crosshair — plus highlights `nearestPoint(geometry, hoverX)` with enlarged dots on both series and a tooltip (foreignObject or a positioned HTML div over the SVG) showing date, lesson title, WPM, accuracy; `mouseleave` clears the hover state. Renders nothing (or a "no data" placeholder) when `computeChartGeometry` returns `null`.
- [x] Step 4 — Rework `frontend/src/lib/stats/Stats.svelte`: add props `onClose: () => void`; add a card-header row with the title and a ✕ close button (`btn btn-ghost btn-sm`, aria-label "Close stats", `onclick={onClose}`) matching `Lessons.svelte`; widen the layout to `w-full max-w-3xl` (the other pages' width) and stack: graph card (new) above the history table card, schema-version card last (or folded into the header — implementer's choice, keep it visible); fetch `AppService.RecentResults(200)` instead of 20; add a lesson filter `$state` ("all" or a lesson id) rendered as a daisyUI `select` above the graph, populated from the distinct `lessonId`s present in the fetched results (titles via the existing `lessonTitle()` helper); the graph receives the filtered results sorted oldest→newest, the table keeps showing the 20 most recent unfiltered runs as today. Empty states: no results at all → keep the current "No exercises completed yet." message and hide the graph card; filter with no matches → "No results for this lesson yet."
- [x] Step 5 — Wire up `frontend/src/App.svelte`: add `relative` to `<main>`'s class list; in the tutor branch render a Stats button `<button class="btn btn-ghost btn-sm absolute right-4 bottom-4" onclick={() => (page = "stats")}>Stats</button>` (only when `page === "tutor"`); pass `onClose={() => (page = "tutor")}` to `<Stats />`. Verify the button doesn't overlap the keyboard/picker column or the finished-state UI at 1100×780.
- [x] Step 6 — Manual verification per the Validation section; fix any layout clipping in the fixed-size window. (Automated render/wiring checks done via headless Chrome + the dev-mode agent bridge, see Deviations & notes; the in-app checks with real backend data need a human at the window.)

## Validation

```sh
cd frontend && deno task test
```

All unit tests pass, including the new `chart.test.ts`.

```sh
cd frontend && deno task build
```

The frontend builds cleanly (TypeScript + Vite).

```sh
wails3 task dev
```

Manual checks in the app window:

1. Tutor page shows a "Stats" button in the bottom-right corner; clicking it opens the Stats page.
2. Stats page has a ✕ button that returns to the tutor page; the app menu's Navigate → Stats/Tutor still works too.
3. With no results recorded: the page shows the empty-state message and no graph.
4. Complete a few runs (or point the app at an existing `machina.db` with results): the graph renders two lines — WPM (left axis) and accuracy (right axis) — with points at each run's time; axis ticks and the legend are readable.
5. The lesson filter lists "All lessons" plus every lesson that has results; picking one lesson shows only that lesson's runs; "All lessons" restores them.
6. Hovering the graph shows the crosshair (vertical + horizontal line following the mouse), the nearest run's dots enlarge on both series, and a tooltip shows date, lesson title, WPM, and accuracy; moving out hides them.
7. The history table below still shows the 20 most recent runs with correct columns.
8. The whole Stats page fits the 1100×780 window without scrolling or clipping.
9. `cd frontend && deno task dev` in a plain browser: the Stats page renders with the empty state, the graph card hidden, and no console errors (backend absent).

## Deviations & notes

- X-axis tick labels: same-day runs (a single practice session) render clock times via `toLocaleTimeString()` rather than the plan's `toLocaleString()` — shorter and cleaner on the axis; multi-day spans use `toLocaleDateString()` as planned.
- The schema-version card was kept as its own card (last), not folded into the header.
- Verification method: beyond `deno task test` and `deno task build`, the rendered UI was checked with headless Chrome against `deno task dev` (port 9245), using the dev-mode agent bridge (`spec/done/2026-08-15-agent-page-source.md`) for DOM capture plus a throwaway CDP script (deleted after use). Verified: the chart renders two polylines + dots + all three axes with correct ticks from fake data; the crosshair (2 dashed lines spanning the plot), nearest-point highlight (2 enlarged dots), and tooltip (date, lesson title, WPM, accuracy) appear on hover and hide on mouseleave; in browser mode the app flows lessons → tutor (Stats button 16px from the corner, no overlap with the keyboard column) → stats (close button, empty state, no graph) → back to tutor. The stale `page-errors.json` entry (Keyboard.svelte, `wails://` scheme, 14:17) predates this work and is from the user's native app session — unrelated.
- Remaining: the Validation section's in-app checks with real backend data (graph from the user's `machina.db`, filter, layout at the real 1100×780 window) need a human at the window; automated checks all pass.
- **Post-done layout fix (user report):** in the app, the stats column was taller than the viewport, so the `overflow-hidden` + centered container clipped the graph card down to its bottom-left "0" label, and the 20-row history table had no scroll. Fix: the stats column is now `h-full` (fills the page container instead of overflowing it), the chart viewBox is 640×240 (renders ~276px tall at card width), the history card is `flex-1 min-h-0` with the table in an `overflow-y-auto` scroller, and the standalone schema-version card was folded into the history header as a badge (the plan allowed folding it into a header). Verified via a temporary 1100×780 headless-Chrome harness replicating the page structure: column fits with the graph fully visible and the table scrolling internally; app flow re-checked (stats opens, empty state, close returns to tutor); `deno task test` (134 pass) and `deno task build` clean.
