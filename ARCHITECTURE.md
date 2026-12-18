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

The frontend toolchain runs on [Deno](https://deno.com/) — there is no Node.js or npm in any workflow. `frontend/deno.json` declares dependencies (`npm:` imports) and tasks; [Vite](https://vite.dev/) drives the dev server and builds, using [esbuild](https://esbuild.github.io/) for TypeScript transforms. Wails bindings are consumed as Deno imports. Workflows that differ from standard Wails are listed [below](#workflows-that-differ-from-standard-wails-nodenpm).

> **Note:** Deno Land joined Cloudflare (announced 2026-10-09). The company will maintain the runtime with monthly bug and security releases only until around October 2027, after which its development ends. The runtime remains open source, and the plan for this project is to keep using Deno if a successor maintainer takes over its development; otherwise the frontend toolchain will need to migrate off it before support ends.

## SQLite

[SQLite](https://www.sqlite.org/index.html) stores local app data in `machina.db`, created on first run in a `machina` subdirectory of the OS user config directory (`$HOME/Library/Application Support/machina/` on macOS, `%AppData%\machina\` on Windows, `$XDG_CONFIG_HOME/machina/` on Linux, default `~/.config`). The `MACHINA_DB` environment variable overrides that path verbatim — the demo pipeline and tests set it so their runs never touch the real database. A legacy database left next to the executable by older versions is copied (never moved) to the new location on first run, when the new-location database does not exist yet; the original stays behind as a backup and is never read again afterwards, so later edits are not clobbered by a re-copy. The `modernc.org/sqlite` driver is pure Go (no cgo), preserving the single-binary, cross-platform story. `db.go` owns the schema: a `meta` table tracks `schema_version`, displayed on the Stats page, with future migrations branching from it. Version 2 added the `results` table, which persists every completed exercise run; the app derives per-lesson best results and the recent history shown on the Stats page from it. Version 3 added the `settings` table, a generic key/value store that holds UI state (the last open page and selected lesson) so the app reopens where the user left off, plus the in-progress exercise state (`exercise_state`: the typed characters, including errors, of the selected lesson's unfinished run) so a restarted app resumes mid-run — the timer deliberately restarts on the first post-resume keystroke, so wall-clock time spent with the app closed never pollutes the resumed run's metrics.

## Demo video

The demo GIF embedded at the top of the README is regenerated with:

```sh
# from $PRO_PATH/machina (macOS only)
mage demovideo
```

The target rebuilds the app unless `bin/machina` is already a macOS binary (delete it to force a fresh build), stages a throwaway copy under `bin/demo/` with a seeded database (~6 weeks of practice history so the Stats graph looks real — the staged app launches with `MACHINA_DB=bin/demo/machina.db`, so the user's own database in the user config directory is never touched), drives the app with scripted keystrokes, a method-picker click, and Navigate-menu clicks while recording the window region with `screencapture`, then encodes the recording to `docs/demo.gif` and a full-quality `bin/demo.mp4` (usable for a GitHub user-attachments upload). Everything under `bin/demo/` is removed afterwards.

First run on a machine requires three one-time macOS permissions for the terminal host running mage: **Automation** (Apple events to System Events), **Accessibility** (synthesised clicks/keystrokes), and **Screen Recording**. `mage recordingPermsGrant` checks all three programmatically (System Events probe, `AXIsProcessTrusted`, `CGPreflightScreenCaptureAccess`) and opens the matching System Settings pane for any that are missing (macOS has no supported way to grant TCC permissions silently from the terminal — `tccutil` can only reset — so the toggles stay manual; a freshly granted Screen Recording permission only takes effect after restarting the host app). It prints `Permissions Granted` once every check passes. TCC grants attach to the app hosting the terminal, so both targets are host-relative: they always operate on exactly the app hosting the terminal that runs them (detected from the process chain, e.g. `dev.zed.Zed` for Zed's agent terminal or `com.googlecode.iterm2` for iTerm2) and never on anything else. Run `mage recordingPermsGrant` from the same terminal as `mage demovideo` and the grants land where the recording needs them. After recording, `mage recordingPermsRevoke` resets all three for that host, equivalent to `tccutil reset <service> <host-bundle-id>` for ScreenCapture, Accessibility, and AppleEvents. Detection handles server-style terminals too (iTerm2 3.7+ runs shells under a detached `iTermServer` process outside the app bundle: the vendor is derived from the server path and matched against running app binaries). When detection still cannot resolve uniquely — e.g. ssh — revoke aborts rather than guessing, and `PERMS_HOST_BUNDLE=<bundle-id>` can pin the host explicitly for either target.

The full cycle for regenerating the demo GIF:

1. From the terminal that will run the recording: `mage recordingPermsGrant` — toggle that host app on in the opened System Settings panes, restart the host app if Screen Recording was freshly granted, and re-run until it prints `Permissions Granted`.
2. `mage demovideo` — rebuilds, stages a throwaway DB, records the scripted session, and regenerates `docs/demo.gif` plus `bin/demo.mp4`.
3. Review the GIF (commit it; the README embeds it at the top).
4. `mage recordingPermsRevoke` — strips all three grants from that host again.

## Workflows that differ from standard Wails (Node/npm)

This repo uses **Deno + Vite** instead of Node.js/npm, which changes a few standard Wails workflows. These are intentional deviations; keep them consistent as the project grows.

| Standard Wails (Node) workflow | This repo |
| --- | --- |
| `npm install` (or `npm run dev`) | `deno install` / `deno task dev` in `frontend/` |
| `wails3 dev` with npm | `wails3 task dev` (wraps the Deno frontend via `build/Taskfile.yml`) |
| `package.json` + `package-lock.json` | `frontend/deno.json` + `frontend/deno.lock` |
| Node bindings generated via `wails3 generate bindings` | `wails3 generate bindings -ts` (TypeScript output), consumed as Deno imports (`frontend/bindings/`) |
| Vite config lives in `vite.config.js`/`.ts` | `frontend/vite.config.ts`, loaded by Deno |
| Build/package via Task directly | `mage builddarwin` / `mage buildwindows` / `mage buildlinux` / `mage buildall` (Mage wraps `wails3 task`; targets are lowercase) |
| Publishing a Homebrew cask (no standard-Wails equivalent) | `mage tapinit` / `mage tapcask` / `mage taprelease` sync the generated `Casks/machina.rb` to the `mozey/homebrew-tap` repo |

Key points:

- There is **no `npm` / `npx` / `node`** in any workflow; use `deno task`.
- Frontend scripts/tasks are defined in `frontend/deno.json`, not `package.json`.
- The native app is still launched with `wails3 task dev`, which internally runs the Deno-based Vite dev server.
- See `build/Taskfile.yml` for how `install:frontend:deps`, `build:frontend`, and `dev:frontend` dispatch to the Deno runner.

## Release

Releases are driven by [Mage](https://magefile.org/) targets in `Magefile.go`, which wrap the per-platform `wails3 task` targets under `build/`. The version comes from the `VERSION` file at the repo root; bump it before cutting a release.

```sh
# from $PRO_PATH/machina

# Build both release artifacts into bin/
mage buildall

# Create the git tag and a DRAFT GitHub release with the artifacts attached.
# Requires gh (https://cli.github.com/) with `gh auth login` done at least once.
mage release
```

`mage release` creates the `v<version>` git tag (unless it already exists), pushes the tag to `origin`, builds all artifacts, then runs `gh release create` with `--draft --generate-notes` for manual review before publishing. Artifacts:

- `bin/machina-<version>-darwin-universal.zip` — the macOS universal `.app` bundle zipped with `ditto` (preserves the bundle layout and resource forks)
- `bin/machina-<version>-windows-amd64.exe` — the Windows executable
- `bin/machina-<version>-linux-amd64` — the Linux executable (raw ELF binary; requires GTK 3 + WebKitGTK 4.1 runtime libraries on the target distro, which desktop distros ship by default)

The Linux artifact cross-compiles via Docker (`build/linux/Taskfile.yml`), since Linux needs CGO for the GTK/WebKit webview. One-time setup on an Apple Silicon Mac:

```sh
# Build the linux/amd64 variant of the wails-cross image (~800MB download,
# ~4GB on disk). The stock setup:docker image is built for the host arch
# (arm64), whose native gcc cannot emit amd64 code.
docker build --platform linux/amd64 --load -t wails-cross-amd64 \
  -f build/docker/Dockerfile.cross build/docker/
```

`mage buildlinux` fails with a clear "Docker image 'wails-cross-amd64' not found" error when this image is missing. macOS and Windows builds never use Docker (native CGO and CGO-free cross-compilation respectively).

### Publishing to the Homebrew tap

The macOS cask lives in the separate `mozey/homebrew-tap` GitHub repo (a Homebrew tap must be a repo named `homebrew-tap`). The cask source of truth is generated in this repo and synced to the tap by Mage targets — never hand-edited in the tap repo. One-time setup:

```sh
# Creates mozey/homebrew-tap on GitHub when absent, clones it into $TAP_DIR
# (default ../homebrew-tap, a sibling of this repo), seeds the README, and
# pushes the cask. Requires gh (https://cli.github.com/) auth.
mage tapinit
```

Per release, after the draft release is reviewed and published:

```sh
mage release                        # creates the draft release
# review the draft on GitHub, then publish it
gh release publish v$(cat VERSION)
mage taprelease                     # syncs Casks/machina.rb to the tap and pushes
```

`mage taprelease` verifies the release asset is publicly reachable first: draft release assets are not, so it fails with a reminder to publish the draft before it will sync the cask. Re-running it for an unchanged version is a no-op (no empty commit, no push). Set `TAP_DIR` to override the tap repo location (default `../homebrew-tap`). `mage tapcask` regenerates the cask locally without the reachability check or git operations.
