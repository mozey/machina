# mozey/machina

Cross-platform typing tutor inspired by [stamina](https://typingsoft.com/stamina.htm), specifically the [alternative finger positioning](https://typingsoft.com/typing.htm)

My motivation for doing this project is partly to learn the underlying technologies as described in [ARCHITECTURE.md](ARCHITECTURE.md), and to practise developing with artificial intelligence: each feature is planned as a self-contained markdown spec in [spec/](spec/) — context, design decisions, verifiable steps, validation commands — then handed off to an AI agent in a fresh session to implement. Completed specs are archived in [spec/done/](spec/done/); the conventions for this workflow (planning, spec lifecycle, roadmap sync, handoff prompt) are defined in my global agent instructions.

![machina typing tutor demo](docs/demo.gif)

## Quick Start

```sh
git clone https://github.com/mozey/machina.git
cd $PRO_PATH/machina

# Install Go dependencies
go mod tidy

# Install frontend dependencies (Deno + Vite, no Node/npm)
cd frontend && deno install && cd ..

# Build the app (single Go binary under bin/)
wails3 build

# Run the binary (macOS/Linux; bin/machina.exe on Windows)
./bin/machina

# Verify: the window opens on the typing tutor, and machina.db is created
# next to the binary. The app version and SQLite schema version are shown in
# the About dialog (macOS menu bar: machina -> About machina).
sqlite3 bin/machina.db 'select value from meta where key="schema_version";'
```

## Dev Workflow

Full app (native window + Go backend + live reload), no manual `wails3 build`:

```sh
# from $PRO_PATH/machina
wails3 task dev
```

This wraps `wails3 dev -config ./build/config.yml -port 9245`, which:

1. builds the app in dev mode (`wails3 build DEV=true`),
2. starts the Vite dev server with HMR on port `9245`,
3. launches the native window pointed at that server.

Frontend-only in a regular browser (no Go backend / Wails runtime):

```sh
cd frontend
deno task dev
# open http://127.0.0.1:9245
```

Pure UI (like the on-screen keyboard) works in this browser mode, but anything
that imports `bindings/` or `/wails/runtime.js` only resolves inside the Wails
shell. `App.svelte` loads the backend binding lazily so the rest of the UI still
renders in the browser.

### Developer tools

The dev build adds an **"Open Developer Tools"** item to the application menu,
opening the Wails webview inspector. Its accelerator is `Option+Cmd+I` on
macOS and `Ctrl+Alt+I` on Windows/Linux. The item is dev-only: the production
build compiles the DevTools code out entirely, so the item does not appear (and
no inspector is available) in a production binary.

To re-enable DevTools in a production build later, build with the `devtools`
tag alongside `production` (e.g. `wails3 build -tags devtools`, which the
Taskfiles thread through as `EXTRA_TAGS`). This recompiles the
`NewOpenDevToolsMenuItem()` / `openDevTools()` paths back in. Note that this
ships a fully functional inspector in the binary, so gate it behind a debug/
internal build rather than making it always-on.

Run the frontend unit tests:

```sh
cd frontend
deno task test
```

## Workflows that differ from standard Wails (Node/npm)

This repo uses **Deno + Vite** instead of Node.js/npm, which changes a few
standard Wails workflows. These are intentional deviations; keep them consistent
as the project grows.

| Standard Wails (Node) workflow | This repo |
| --- | --- |
| `npm install` (or `npm run dev`) | `deno install` / `deno task dev` in `frontend/` |
| `wails3 dev` with npm | `wails3 task dev` (wraps the Deno frontend via `build/Taskfile.yml`) |
| `package.json` + `package-lock.json` | `frontend/deno.json` + `frontend/deno.lock` |
| Node bindings generated via `wails3 generate bindings` | `wails3 generate bindings -ts` (TypeScript output), consumed as Deno imports (`frontend/bindings/`) |
| Vite config lives in `vite.config.js`/`.ts` | `frontend/vite.config.ts`, loaded by Deno |
| Build/package via Task directly | `mage builddarwin` / `mage buildwindows` / `mage buildlinux` / `mage buildall` (Mage wraps `wails3 task`; targets are lowercase) |

Key points:

- There is **no `npm` / `npx` / `node`** in any workflow; use `deno task`.
- Frontend scripts/tasks are defined in `frontend/deno.json`, not `package.json`.
- The native app is still launched with `wails3 task dev`, which internally runs
  the Deno-based Vite dev server.
- See `build/Taskfile.yml` for how `install:frontend:deps`, `build:frontend`,
  and `dev:frontend` dispatch to the Deno runner.

## Demo video

The demo GIF at the top of this README is regenerated with:

```sh
# from $PRO_PATH/machina (macOS only)
mage demovideo
```

The target rebuilds the app unless `bin/machina` is already a macOS binary (delete it to force a fresh build), stages a throwaway copy under `bin/demo/` with a seeded database (~6 weeks of practice history so the Stats graph looks real — the user's own `machina.db` is never touched), drives the app with scripted keystrokes, a method-picker click, and Navigate-menu clicks while recording the window region with `screencapture`, then encodes the recording to `docs/demo.gif` and a full-quality `bin/demo.mp4` (usable for a GitHub user-attachments upload). Everything under `bin/demo/` is removed afterwards.

First run on a machine requires three one-time macOS permissions for the terminal host running mage: **Automation** (Apple events to System Events), **Accessibility** (synthesised clicks/keystrokes), and **Screen Recording**. `mage recordingPermsGrant` checks all three programmatically (System Events probe, `AXIsProcessTrusted`, `CGPreflightScreenCaptureAccess`) and opens the matching System Settings pane for any that are missing (macOS has no supported way to grant TCC permissions silently from the terminal — `tccutil` can only reset — so the toggles stay manual; a freshly granted Screen Recording permission only takes effect after restarting the host app). It prints `Permissions Granted` once every check passes. TCC grants attach to the app hosting the terminal, so both targets are host-relative: they always operate on exactly the app hosting the terminal that runs them (detected from the process chain, e.g. `dev.zed.Zed` for Zed's agent terminal or `com.googlecode.iterm2` for iTerm2) and never on anything else. Run `mage recordingPermsGrant` from the same terminal as `mage demovideo` and the grants land where the recording needs them. After recording, `mage recordingPermsRevoke` resets all three for that host, equivalent to `tccutil reset <service> <host-bundle-id>` for ScreenCapture, Accessibility, and AppleEvents. Detection handles server-style terminals too (iTerm2 3.7+ runs shells under a detached `iTermServer` process outside the app bundle: the vendor is derived from the server path and matched against running app binaries). When detection still cannot resolve uniquely — e.g. ssh — revoke aborts rather than guessing, and `PERMS_HOST_BUNDLE=<bundle-id>` can pin the host explicitly for either target.

The full cycle for regenerating the demo GIF:

1. From the terminal that will run the recording: `mage recordingPermsGrant` — toggle that host app on in the opened System Settings panes, restart the host app if Screen Recording was freshly granted, and re-run until it prints `Permissions Granted`.
2. `mage demovideo` — rebuilds, stages a throwaway DB, records the scripted session, and regenerates `docs/demo.gif` plus `bin/demo.mp4`.
3. Review the GIF (commit it; the README embeds it at the top).
4. `mage recordingPermsRevoke` — strips all three grants from that host again.

## Release

Releases are driven by [Mage](https://magefile.org/) targets in `Magefile.go`,
which wrap the per-platform `wails3 task` targets under `build/`. The version
comes from the `VERSION` file at the repo root (currently `0.1.0`); bump it
before cutting a release.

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

### macOS: opening a downloaded build

The macOS `.app` is ad-hoc signed (no Developer ID certificate), so Gatekeeper
cannot verify its publisher. A copy downloaded from a release is quarantined by
the browser and macOS blocks it with a security warning ("cannot verify the
developer", or "damaged and can't be opened" on newer macOS). Builds run
locally from `bin/` are not quarantined and open without a warning.

To open a downloaded build, remove the quarantine attribute after unzipping:

```sh
xattr -dr com.apple.quarantine machina.app
```

Alternatively, right-click the app and choose Open, or use System Settings →
Privacy & Security → "Open Anyway" (the right-click route may not work for the
"damaged" variant). The proper fix is signing with a Developer ID Application
certificate and notarizing — `build/darwin/Taskfile.yml` already has `sign` and
`sign:notarize` targets for when that is set up.
