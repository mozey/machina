# Add a Stats page and move backend version there

Status: done
Created: 2026-08-17

## Context

Today `machina/frontend/src/App.svelte` renders everything on one page, in
order: the `machina` heading, a "Backend" card showing the SQLite schema
version, `<Exercise />`, and `<Keyboard />`. The schema version is fetched in
`App.svelte`'s `onMount` by lazy-importing the generated binding
(`../bindings/machina`) and calling `AppService.SchemaVersion()` (see
`machina/appservice.go`).

This feature splits the UI into two pages:

- **Typing tutor** (the page shown on launch): only the lesson (`Exercise`) and
  the on-screen keyboard (`Keyboard`).
- **Stats**: the backend version card (moved from the tutor page) plus a
  *stub* for exercise results/history (not implemented yet).

Navigation between pages is driven by a **native application-menu item** (the
macOS menu bar), matching the existing "Open Developer Tools" item in
`machina/main.go`. The menu item emits a Wails event that the frontend listens
for and uses to switch pages.

The window is also made a **fixed size** (non-resizable) and the UI must
**never scroll vertically** — everything must fit within the fixed window.

### Window size

The current window is `1000×618` (`machina/main.go` L56-57), sized to the golden
ratio. With the backend card and heading removed from the tutor page, the
remaining content (exercise card + keyboard) is roughly 520–620px tall
depending on whether the exercise is in its "finished" (results) state. The
macOS hidden-inset title bar reserves a 50px band at the top
(`InvisibleTitleBarHeight: 50`), so the usable content height is window height
minus ~50px.

A slightly larger fixed size is chosen: **`1100×720`**. This leaves comfortable
headroom for the finished-results state and the 50px macOS inset. The golden
ratio is intentionally dropped in favour of fitting the content; the
`main.go` comment that references the golden ratio must be updated.

### Key decisions and rejected alternatives

- **Native menu item + Wails event (chosen).** The user explicitly asked for a
  native menu item. The menu item's `OnClick` emits a Wails event
  (`app.Events.Emit`), and the frontend subscribes via
  `Events.On` from `@wailsio/runtime`. This is the idiomatic Wails v3 way to
  push a native action into the webview.
  - Rejected: an in-app tab/button. Simpler and cross-platform, but the user
    asked for a native menu item.
  - Rejected: a Svelte router library. Two pages don't justify a dependency;
    a single `$state` page variable is enough.

- **Two menu items under a "Navigate" submenu (chosen).** macOS requires every
  top-level menu entry to be a submenu (see the deviation note in
  `spec/done/2026-08-17-add-devtools-menu-item.md`). A single "Navigate"
  submenu holds "Typing Tutor" and "Stats" so the user can move in both
  directions from the menu bar.
  - Rejected: a single "Stats" item with no way back. The user can't return to
    the tutor without a second item (or an in-app back button).

- **Page state lives in `App.svelte` (chosen).** A `$state` union
  `"tutor" | "stats"` toggles which component renders. No separate navigation
  module; two states don't warrant the extra indirection.

- **Exercise history is a stub only.** The user asked to stub it, not
  implement it. The stub is an empty-state card; the real persistence design is
  already sketched in `spec/done/2026-08-15-typing-exercises.md` ("Persistence"
  and "Additional metrics"), which the implementer should not implement here.

### Note to reconsider on other platforms

The native menu item and the `app.Events.Emit` → `Events.On` plumbing are
platform-agnostic in Wails v3, so they should work on Windows/Linux too.
However, this plan is authored and validated against macOS only (the app's
practical target — see `README.md` and `build/darwin/Taskfile.yml`). When
Windows/Linux support is added, re-verify:

- The menu bar structure (Windows/Linux use a standard in-window menu bar, not
  the macOS global bar; top-level items need not be submenus there).
- The fixed-size / no-scroll layout, which on macOS accounts for the 50px
  hidden-inset title bar but on Windows/Linux uses the standard OS frame (no
  inset). See also the "Note to reconsider later" in
  `spec/2026-08-17-fix-window-control-titlebar-overlap.md`.

## Constraints

- Svelte 5 / TypeScript / Tailwind v4 / daisyUI v5, Deno + Vite (no Node/npm).
  See `machina/ARCHITECTURE.md`.
- Do not change the Go backend service surface (`appservice.go` /
  `db.go`). The schema-version call is only *moved* to the Stats page, not
  re-implemented. No new bindings.
- Do not implement exercise results/history persistence; stub it only.
- Keep the existing "Open Developer Tools" menu item working.
- The frontend must still render in plain-browser mode (`deno task dev`) where
  the Wails runtime is unavailable — the event subscription must be guarded the
  same way the existing binding import is (lazy import + try/catch).
- No vertical scrollbar anywhere; all content fits the fixed window.

## Plan

- [x] Step 1 — Create the Stats page component
  `machina/frontend/src/lib/stats/Stats.svelte`.

  Move the backend-version logic out of `App.svelte` into this component:
  `schemaVersion`/`backendAvailable` `$state`, the `onMount` that lazy-imports
  `../bindings/machina` and calls `AppService.SchemaVersion()`, and the
  "Backend" card markup (title, "SQLite schema version:", the
  `browser mode` badge vs. the schema-version badge). Drop the placeholder
  `btn-primary` button that currently sits in that card.

  Add a second card below it as the **stub** for exercise results/history: a
  `card` with a title like "Exercise history" and an empty-state body (e.g.
  "No exercises completed yet."), with a short code comment pointing at the
  persistence design in `spec/done/2026-08-15-typing-exercises.md`.

  Verifiable outcome: `Stats.svelte` compiles and, when rendered, shows the
  backend version card and the empty history stub.

- [x] Step 2 — Add page state and render the two pages in
  `machina/frontend/src/App.svelte`.

  Add `let page = $state<"tutor" | "stats">("tutor");`. Remove the `machina`
  heading, the backend card, and the schema-version `onMount` logic (now in
  `Stats.svelte`). Render conditionally:

  ```svelte
  {#if page === "tutor"}
    <Exercise />
    <Keyboard />
  {:else}
    <Stats />
  {/if}
  ```

  Import `Stats` from `./lib/stats/Stats.svelte`.

  Verifiable outcome: on launch the app shows only the lesson and keyboard;
  no heading, no backend card.

- [x] Step 3 — Add the native menu items in `machina/main.go`.

  Extend the existing menu block (after the `View` submenu) with a "Navigate"
  submenu whose two items emit a `navigate` event:

  ```go
  navigate := menu.AddSubmenu("Navigate")
  navigate.Add("Typing Tutor").OnClick(func(ctx *application.Context) {
      app.Events.Emit(&application.WailsEvent{Name: "navigate", Data: "tutor"})
  })
  navigate.Add("Stats").OnClick(func(ctx *application.Context) {
      app.Events.Emit(&application.WailsEvent{Name: "navigate", Data: "stats"})
  })
  ```

  Verifiable outcome: `main.go` compiles; the macOS menu bar shows a
  "Navigate" submenu with "Typing Tutor" and "Stats".

  > **Verify at implementation time** (Wails v3 beta.8, per
  > `go.mod`): confirm the exact signatures of `app.Events.Emit`,
  > `application.WailsEvent`, `MenuItem.OnClick`, and `Menu.AddSubmenu(...).Add(...)`.
  > The DevTools plan (`spec/done/2026-08-17-add-devtools-menu-item.md`) hit a
  > `Menu.Add` signature mismatch in this same beta, so do not assume these
  > signatures — check them against the installed module and record any
  > deviation in "Deviations & notes".

- [x] Step 4 — Subscribe to the `navigate` event in
  `machina/frontend/src/App.svelte`.

  In `onMount`, lazy-import `Events` from `@wailsio/runtime` inside a
  `try/catch` (mirroring the existing binding import) and register a listener
  that sets `page`:

  ```ts
  onMount(async () => {
    try {
      const { Events } = await import("@wailsio/runtime");
      Events.On("navigate", (data) => {
        if (data === "tutor" || data === "stats") page = data;
      });
    } catch {
      // Browser mode: no Wails runtime; stay on the tutor page.
    }
  });
  ```

  Verifiable outcome: selecting "Stats" in the menu switches to the Stats page;
  selecting "Typing Tutor" switches back. In browser mode the app still renders
  (on the tutor page) without errors.

  > **Verify at implementation time**: confirm the `Events.On` callback receives
  > the event `Data` payload directly (a string here), and that
  > `@wailsio/runtime`'s `Events` export is the correct import path for beta.8.

- [x] Step 5 — Make the window a fixed size in `machina/main.go`.

  Change the window options: set `Width: 1100`, `Height: 720`, and add
  `DisableResize: true`. Update the comment on L55 that references the golden
  ratio (it no longer applies).

  Verifiable outcome: the window opens at `1100×720` and cannot be resized.

  > **Verify at implementation time**: confirm the exact field name for
  > disabling resize on `application.WebviewWindowOptions` in beta.8
  > (`DisableResize` is expected; if it differs, record the deviation).

- [x] Step 6 — Remove vertical scrolling and constrain the layout to the
  window.

  In `machina/frontend/src/styles/input.css`, add a base layer so the document
  and app root fill the viewport and never scroll:

  ```css
  @layer base {
    html,
    body {
      height: 100%;
      overflow: hidden;
    }
    #app {
      height: 100%;
    }
  }
  ```

  In `App.svelte`, change the `<main>` container from `min-h-screen` to a
  fixed-height, non-scrolling shell (e.g. `h-full overflow-hidden`), keeping the
  `flex flex-col items-center justify-center gap-8 bg-base-300 p-8` layout so
  content stays centered within the fixed window.

  Verifiable outcome: no vertical scrollbar appears on either page; the tutor
  content (including the finished-results state) and the Stats content all fit
  within the `1100×720` window.

- [x] Step 7 — Update `machina/README.md`.

  The Quick Start "Verify" step currently says the window "shows the schema
  version". Update it to reflect the new layout: the window opens on the typing
  tutor, and the schema version is shown on the Stats page (opened via the
  **Navigate → Stats** menu item).

  Verifiable outcome: `README.md` accurately describes the launch page and how
  to reach the schema version.

## Validation

```sh
# from $PRO_PATH/machina/frontend
deno task test
```

Expected: all tests pass (existing keyboard/exercise tests unaffected; no new
tests are required for this UI-only change, but none may break).

```sh
# from $PRO_PATH/machina/frontend
deno task build
```

Expected: Vite production build completes without errors (validates the new
`Stats.svelte` and the edited `App.svelte` compile).

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Expected: the native window opens at a fixed `1100×720` size on the typing
tutor (lesson + keyboard only).

Manual checks:

- The window cannot be resized; no vertical scrollbar appears.
- The tutor page shows only the lesson and keyboard (no heading, no backend
  card), and the finished-results state still fits without scrolling.
- **Navigate → Stats** opens the Stats page showing the SQLite schema version
  and the empty "Exercise history" stub.
- **Navigate → Typing Tutor** returns to the tutor page.
- The existing **View → Open Developer Tools** item still works.
- `deno task dev` (browser mode) still renders the tutor page without errors.

## Deviations & notes

- **Step 3 Go API differs from the plan's snippet.** In Wails v3 beta.8, there
  is no `application.WailsEvent` type and `app.Events` does not exist. The app's
  event manager is `app.Event` (an `*EventManager`), and custom events use the
  `CustomEvent` type. `EventManager.Emit` has signature
  `Emit(name string, data ...any) bool` rather than
  `Emit(*application.WailsEvent)`. Implemented
  `app.Event.Emit("navigate", "tutor")` / `("navigate", "stats")` instead.

- **Step 3/4 event payload shape.** The frontend `Events.On` callback receives a
  `WailsEvent` object (with a `.data` field), not the raw payload. The handler
  reads `event.data` and compares it to `"tutor"` / `"stats"`. Verified against
  the installed `@wailsio/runtime@3.0.0-beta.8` (`types/events.d.ts` and
  `dist/events.js`).

- **Step 4 import path is correct.** `Events` is exported from `@wailsio/runtime`
  (`types/index.d.ts` re-exports `* as Events`), so the lazy
  `import("@wailsio/runtime")` + `Events.On` approach matches beta.8. The callback
  is `WailsEventCallback` receiving a `WailsEvent` (see above).

- **Step 1 binding import path.** `Stats.svelte` lives one directory deeper than
  `App.svelte` (`src/lib/stats/`), so the lazy binding import is
  `../../../bindings/machina` (not `../bindings/machina`).

- **Validation scoping.** `go build ./...` fails on the pre-existing
  `machina/build/ios` directory ("function main is undeclared in the main
  package"), unrelated to this change; `go build .` (the main module) succeeds.
  The frontend `deno task build` and `deno task test` both pass.