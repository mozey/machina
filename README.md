# mozey/machina

Cross-platform typing tutor inspired by [stamina](https://typingsoft.com/stamina.htm), specifically the [alternative finger positioning](https://typingsoft.com/typing.htm)

My motivation for doing this project is partly to learn the underlying technologies as described in [ARCHITECTURE.md](ARCHITECTURE.md), and to practise developing with artificial intelligence: each feature is planned as a self-contained markdown spec in [spec/](spec/) — context, design decisions, verifiable steps, validation commands — then handed off to an AI agent in a fresh session to implement. Completed specs are archived in [spec/done/](spec/done/); the conventions for this workflow (planning, spec lifecycle, roadmap sync, handoff prompt) are defined in my global agent instructions.

![machina typing tutor demo](docs/demo.gif)

The demo GIF is regenerated with `mage demovideo` (macOS only) — see [ARCHITECTURE.md](ARCHITECTURE.md) for the full recording pipeline and the macOS permissions it needs.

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

# Verify: the window opens on the typing tutor, and the SQLite database is
# created in a machina subdirectory of the OS user config directory
# ($HOME/Library/Application Support/machina/ on macOS, %AppData%\machina\
# on Windows, $XDG_CONFIG_HOME/machina/ on Linux, default ~/.config).
# The app version and SQLite schema version are shown in the About dialog
# (macOS menu bar: machina -> About machina).
sqlite3 "$HOME/Library/Application Support/machina/machina.db" \
  'select value from meta where key="schema_version";'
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
| Publishing a Homebrew cask (no standard-Wails equivalent) | `mage tapinit` / `mage tapcask` / `mage taprelease` sync the generated `Casks/machina.rb` to the `mozey/homebrew-tap` repo |

Key points:

- There is **no `npm` / `npx` / `node`** in any workflow; use `deno task`.
- Frontend scripts/tasks are defined in `frontend/deno.json`, not `package.json`.
- The native app is still launched with `wails3 task dev`, which internally runs
  the Deno-based Vite dev server.
- See `build/Taskfile.yml` for how `install:frontend:deps`, `build:frontend`,
  and `dev:frontend` dispatch to the Deno runner.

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

### macOS: installing and opening a build

The macOS `.app` is ad-hoc signed (no Developer ID certificate), so Gatekeeper cannot verify its publisher. How a copy reaches your machine determines whether macOS blocks it:

**Homebrew — no Gatekeeper warning (recommended):**

```sh
brew install --cask --no-quarantine mozey/tap/machina
```

`--no-quarantine` matters: Homebrew quarantines cask downloads by default, and because the app is ad-hoc signed, a quarantined copy is blocked by Gatekeeper — often silently (`open -a machina` appears to do nothing). With the flag the app opens with no warning. To make it permanent, add `export HOMEBREW_CASK_OPTS="--no-quarantine"` to your shell profile.

**Direct download with `curl` — no Gatekeeper warning:**

```sh
curl -fLO https://github.com/mozey/machina/releases/download/v<version>/machina-<version>-darwin-universal.zip
unzip machina-<version>-darwin-universal.zip
open machina.app
```

Same mechanism as Homebrew: `curl` does not quarantine the download.

**Browser download — macOS will warn.** The browser quarantines the zip and macOS blocks the app ("cannot verify the developer", or "damaged and can't be opened" on Sequoia+). After unzipping, either remove the quarantine attribute:

```sh
xattr -dr com.apple.quarantine machina.app
```

or open System Settings → Privacy & Security → "Open Anyway" (right-click → Open does not work for unsigned apps on macOS Sequoia and later).

Builds run locally from `bin/` are not quarantined and open without a warning. The proper fix for browser downloads is signing with a Developer ID Application certificate and notarizing — `build/darwin/Taskfile.yml` already has `sign` and `sign:notarize` targets for when that is set up.
