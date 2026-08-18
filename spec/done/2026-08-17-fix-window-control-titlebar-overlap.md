# Fix window controls overlapping the app title

Status: done
Created: 2026-08-17

## Context

On macOS, `main.go` configures the window with a hidden inset title bar:

```go
Mac: application.MacWindow{
    InvisibleTitleBarHeight: 50,
    Backdrop:                application.MacBackdropTranslucent,
    TitleBar:                application.MacTitleBarHiddenInset,
},
```

(`machina/main.go` L58-62). With `MacTitleBarHiddenInset`, the webview content
extends up underneath the title bar so the page can render its own "custom"
title bar look. The native macOS traffic-light buttons (close / minimize /
zoom) sit in the top-left of this 50px inset area and are drawn *over* the
webview.

`machina/frontend/src/App.svelte` (L31) renders the app title as the first
element:

```svelte
<main class="flex min-h-screen flex-col items-center justify-center gap-8 bg-base-300 p-8">
  <h1 class="text-4xl font-bold">machina</h1>
```

`main` is `justify-center`, so the `<h1>` is vertically centered and rises into
the top 50px title bar region on short windows, colliding with the
close/minimize buttons. There is no top drag region and no top padding, so the
content is not pushed below the traffic lights.

The overlap is macOS-only today: `main.go` only sets `MacWindow` options, so
Windows/Linux use the standard OS window frame (native title bar + buttons),
which never overlap webview content. The app's OS target is macOS in practice
(`README.md` dev flow, `build/darwin/Taskfile.yml`).

### Key decisions and rejected alternatives

- **Reserve the title bar area only (chosen).** Keep the hidden inset title
  bar and add top padding + a draggable region in the frontend so content sits
  below the traffic lights. Minimal, contained to the frontend.
- **Build a unified custom titlebar on all platforms.** Adds cross-platform
  window-control bindings and frameless windows everywhere; out of scope for a
  macOS-only bug and much larger.
- **Switch away from `MacTitleBarHiddenInset`** (e.g. to a normal title bar).
  Removes the native "traffic-light-over-content" layout entirely but changes
  the app's look and loses the translucent backdrop the plan author chose;
  rejected to preserve existing design intent.
- **`-webkit-app-region: drag` without top padding.** Would make the whole top
  edge draggable but not fix the visual overlap, so it's not sufficient on its
  own.

### Note to reconsider later

If the overlap is ever reported on **Windows or Linux** (i.e. webview content
colliding with window controls), re-open this plan. That would mean the window
was switched to a frameless/custom configuration in `main.go` or a platform
Taskfile, and the fix would need platform-aware window-control bindings rather
than the macOS-specific approach below.

## Constraints

- Do not change `main.go` window configuration. The `MacWindow` block stays as
  is.
- Keep changes in the frontend. No new Go code, no new bindings.
- Preserve the current Svelte 5 / Tailwind v4 / daisyUI v5 stack (`machina/
  ARCHITECTURE.md`). Prefer Tailwind utility classes over bespoke CSS.
- Do not add `-webkit-app-region: no-drag` inside the drag region: the region
  must only cover empty spacer, not interactive content.
- Keep the layout centered (`justify-center`) as today; only add the reserved
  top band.

## Plan

- [x] Step 1 — Reserve the macOS title bar height at the top of the app shell.
  In `machina/frontend/src/App.svelte`, add a fixed-height top band inside
  `<main>` (before the centered content) that is (a) `h-[50px]` tall to match
  `InvisibleTitleBarHeight: 50` and (b) marked `[-webkit-app-region:drag]` so
  the empty strip is draggable. Wrap the existing centered content in a
  `flex-1` container so the overall `main` keeps `min-h-screen` and centers the
  content in the remaining space below the band.

  Concretely, change `<main>` to add `flex-col` (already present) and restructure
  so the band sits above a `flex flex-1 flex-col items-center justify-center`
  wrapper that holds the `<h1>` and the cards.

  Verifiable outcome: the top 50px strip has the drag region and the centered
  content starts below it.

- [x] Step 2 — Guard the drag region so it only applies on macOS. macOS
  traffic lights are top-left, so the reserved band is macOS-specific; on
  Windows/Linux (standard frame) the band would be dead space. Add a platform
  check in the `<script>` block and apply the drag class conditionally.

  Define a module-level constant, e.g.:
  ```ts
  // Native traffic lights overlap the webview only on macOS's hidden inset
  // title bar (main.go MacTitleBarHiddenInset); other platforms use the
  // standard OS frame.
  const isMac =
    typeof navigator !== "undefined" && /Mac/.test(navigator.platform);
  ```
  Use it to render the band (and its drag class) only when `isMac`, e.g.
  `{#if isMac}<div class="h-[50px] [-webkit-app-region:drag]" aria-hidden="true"></div>{/if}`.

  Verifiable outcome: band and drag region present only on macOS.

- [x] Step 3 — Verify the layout still centers and the title no longer
  overlaps. Run the build and the app per the Validation section; confirm the
  `machina` heading is fully below the traffic lights and the empty top strip
  can drag the window.

## Validation

```sh
# from $PRO_PATH/machina/frontend
deno task build
# from $PRO_PATH/machina/frontend
deno task test
# from $PRO_PATH/machina
wails3 task dev
```

Expected outcomes:

- `deno task build` succeeds and produces `frontend/dist/`.
- `deno task test` passes (existing keyboard/exercise tests unaffected).
- In the running macOS window, with the window at its default 1000x618 size and
  when resized short: the `machina` heading and cards render fully below the
  close/minimize/zoom buttons — no overlap.
- The empty top 50px strip drags the window; clicking it does nothing else.
- On a Windows/Linux build (if available) the app still shows the standard OS
  frame and no extra band appears.

## Deviations & notes

- **Root cause was corrected after initial implementation.** The original plan
  attributed the overlap to the webview `<h1>machina</h1>` and used Electron's
  `-webkit-app-region` drag API plus `navigator.platform`. Neither assumption
  was correct for this Wails v3 project. Findings during implementation:

  - The overlapping "machina" in the top-left was a stray text node caused by
    malformed HTML in `frontend/index.html`
    (`<title></title>machina</title>`), not the styled `<h1>` (which measures
    well below the traffic lights). Fixed by writing a proper
    `<title>machina</title>`.
  - Wails v3 does not use `-webkit-app-region`. Its drag runtime reads the CSS
    custom property `--wails-draggable: drag` (see `drag.js`), so the band now
    uses `[--wails-draggable:drag]`.
  - Platform detection now uses `System.Environment()` (async) with a
    `navigator.platform` fallback for browser mode, rather than only
    `navigator.platform`. `System.IsMac()` was avoided because it reads
    `window._wails.environment.OS` synchronously before it is reliably
    populated.

- **Deviated from the plan's "do not change `main.go`" constraint.** The
  window title placeholder `Title: "Window 1"` was changed to
  `Title: "machina"` so the OS window title is correct on Windows/Linux (and in
  the macOS Dock / alt-tab). This was agreed with the user after establishing
  that the actual overlap cause was not the frontend content.

- Implemented Steps 1–2 in `machina/frontend/src/App.svelte`: the conditional
  `h-[50px]` band, the drag class (now `--wails-draggable`), and the wrapped
  centered content. Kept `h-[50px]` rather than the Tailwind shorthand `h-12.5`
  to mirror `InvisibleTitleBarHeight: 50` in `main.go`.

- Validation: `deno task build` succeeded (produced `frontend/dist/`);
  `deno task test` passed (41 tests). The macOS window behavior (drag region,
  no overlap) was not manually verified in a running window.
