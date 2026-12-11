# Architecture

Machina is a cross-platform desktop typing tutor built as a single Go binary: a [Go](https://go.dev/) process hosts a native window with an embedded webview, serves the compiled frontend from the binary itself, and stores all data locally in SQLite. There is no server and no network dependency; the app runs offline.

## Go single binary

Go is both the application language and the packaging story. `main.go` embeds the built frontend (`go:embed all:frontend/dist`), opens the SQLite store, registers the app services, creates the window, and runs until exit. Everything ships in one executable under `bin/`.

## Wails

[Wails](https://wails.io/) provides the cross-platform desktop shell: native window, webview, application menus, and events.

- Go struct methods are exposed to the frontend through generated bindings in `frontend/bindings/`; `AppService` in `appservice.go` is the current example (`SchemaVersion()`).
- Menu items drive the frontend via Wails events: the Navigate menu emits `navigate` events (`tutor`, `stats`) that `App.svelte` listens for to switch pages.
- The window is fixed-size (1100×720), sized to fit the lesson plus the on-screen keyboard without scrolling, with a translucent hidden-inset title bar on macOS.
- An "Open Developer Tools" menu item exists in dev builds only; production builds compile it out (see README).

## Svelte + TypeScript

The UI is a [Svelte](https://svelte.dev/) app written in [TypeScript](https://www.typescriptlang.org/) under `frontend/src`, with page switching in `App.svelte`.

- `lib/keyboard` — the on-screen keyboard: physical layouts defined as data (ANSI first), finger/hand assignment attached to each key, and highlighting driven by `KeyboardEvent.code` so feedback tracks the physical key regardless of the OS layout.
- `lib/exercise` — typing exercises: a pure engine, input mapping, and metrics, rendering the currently selected lesson.
- `lib/curriculum` — the lesson catalog (an ordered list of categorized lessons) and the lesson-selection page.
- `lib/stats` — the stats page, reading from SQLite via the backend bindings.
- Backend bindings are imported lazily so pure-UI parts still render in a plain browser during development.

## Tailwind CSS + daisyUI

Styling is [Tailwind CSS](https://tailwindcss.com/) utility classes with [daisyUI](https://daisyui.com/) components on top, wired in as Vite plugins; global styles live in `frontend/src/styles`.

## Deno + Vite

The frontend toolchain runs on [Deno](https://deno.com/) — there is no Node.js or npm in any workflow. `frontend/deno.json` declares dependencies (`npm:` imports) and tasks; [Vite](https://vite.dev/) drives the dev server and builds, using [esbuild](https://esbuild.github.io/) for TypeScript transforms. Wails bindings are consumed as Deno imports. Workflows that differ from standard Wails are listed in the README.

> **Note:** Deno Land joined Cloudflare (announced 2026-10-09). The company will maintain the runtime with monthly bug and security releases only until around October 2027, after which its development ends. The runtime remains open source, and the plan for this project is to keep using Deno if a successor maintainer takes over its development; otherwise the frontend toolchain will need to migrate off it before support ends.

## SQLite

[SQLite](https://www.sqlite.org/index.html) stores local app data in `machina.db`, created next to the executable on first run. The `modernc.org/sqlite` driver is pure Go (no cgo), preserving the single-binary, cross-platform story. `db.go` owns the schema: a `meta` table tracks `schema_version`, displayed on the Stats page, with future migrations branching from it. Version 2 added the `results` table, which persists every completed exercise run; the app derives per-lesson best results and the recent history shown on the Stats page from it. Version 3 added the `settings` table, a generic key/value store that holds UI state (the last open page and selected lesson) so the app reopens where the user left off, plus the in-progress exercise state (`exercise_state`: the typed characters, including errors, of the selected lesson's unfinished run) so a restarted app resumes mid-run — the timer deliberately restarts on the first post-resume keystroke, so wall-clock time spent with the app closed never pollutes the resumed run's metrics. Pages are generic destinations — the lessons list and Stats are equal citizens, as are future pages (lesson info, techniques, …) — so new pages extend the persisted `page` union in `App.svelte` rather than special-casing startup.
