# mozey/machina

Cross-platform typing tutor inspired by [stamina](https://typingsoft.com/stamina.htm), specifically the [alternative finger positioning](https://typingsoft.com/typing.htm)

My motivation for doing this project is partly to learn the underlying technologies as described in [ARCHITECTURE.md](ARCHITECTURE.md), and to practise developing with artificial intelligence: each feature is planned as a self-contained markdown spec in [spec/](spec/) — context, design decisions, verifiable steps, validation commands — then handed off to an AI agent in a fresh session to implement. Completed specs are archived in [spec/done/](spec/done/); the conventions for this workflow (planning, spec lifecycle, roadmap sync, handoff prompt) are defined in my global agent instructions.

![machina typing tutor demo](docs/demo.gif)

The demo GIF is regenerated with `mage demovideo` (macOS only) — see [ARCHITECTURE.md](ARCHITECTURE.md) for the full recording pipeline and the macOS permissions it needs.

## Install

**macOS — Homebrew (recommended):**

```sh
brew install --cask --no-quarantine mozey/tap/machina
```

**macOS — direct download:**

```sh
curl -fLO https://github.com/mozey/machina/releases/download/v<version>/machina-<version>-darwin-universal.zip
unzip machina-<version>-darwin-universal.zip
open machina.app
```

**Windows:**

Download `machina-<version>-windows-amd64.exe` from [GitHub releases](https://github.com/mozey/machina/releases) and run it.

**Linux:**

```sh
curl -fLO https://github.com/mozey/machina/releases/download/v<version>/machina-<version>-linux-amd64
chmod +x machina-<version>-linux-amd64
./machina-<version>-linux-amd64
```

Requires GTK 3 + WebKitGTK 4.1 runtime libraries, which desktop distros ship by default.

**Browser download (macOS) — macOS will warn.** The browser quarantines the zip and macOS blocks the app. After unzipping, either remove the quarantine attribute:

```sh
xattr -dr com.apple.quarantine machina.app
```

or use System Settings → Privacy & Security → "Open Anyway" (right-click → Open does not work for unsigned apps on macOS Sequoia and later).

**Build from source:** see [Build](#build).

## Dev Workflow

From a fresh clone:

```sh
git clone https://github.com/mozey/machina.git
cd $PRO_PATH/machina

# Install Go dependencies
go mod tidy

# Install frontend dependencies (Deno + Vite, no Node/npm)
cd frontend && deno install && cd ..
```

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

Pure UI (like the on-screen keyboard) works in this browser mode, but anything that imports `bindings/` or `/wails/runtime.js` only resolves inside the Wails shell. `App.svelte` loads the backend binding lazily so the rest of the UI still renders in the browser.

The dev build adds an **"Open Developer Tools"** item to the application menu (Option+Cmd+I on macOS, Ctrl+Alt+I on Windows/Linux), opening the Wails webview inspector. Production builds compile the DevTools code out entirely, so the item does not appear there. To re-enable it in a production build, add the `devtools` tag alongside `production` (e.g. `wails3 build -tags devtools`, which the Taskfiles thread through as `EXTRA_TAGS`) — note this ships a fully functional inspector in the binary, so gate it behind a debug/internal build rather than making it always-on.

Run the frontend unit tests:

```sh
cd frontend
deno task test
```

## Build

Build the app as a single Go binary under `bin/`:

```sh
# from $PRO_PATH/machina
wails3 build

# Run the binary (macOS/Linux; bin/machina.exe on Windows)
./bin/machina
```

Verify: the window opens on the typing tutor, and the SQLite database is created in a `machina` subdirectory of the OS user config directory ($HOME/Library/Application Support/machina/ on macOS, %AppData%\machina\ on Windows, $XDG_CONFIG_HOME/machina/ on Linux, default ~/.config). The app version and SQLite schema version are shown in the About dialog (macOS menu bar: machina -> About machina).

```sh
sqlite3 "$HOME/Library/Application Support/machina/machina.db" \
  'select value from meta where key="schema_version";'
```

Release artifacts for all platforms are built with [Mage](https://magefile.org/) targets, which wrap the per-platform `wails3 task` targets under `build/` (targets are lowercase):

```sh
# from $PRO_PATH/machina
mage buildall
```

Artifacts land in `bin/`: `machina-<version>-darwin-universal.zip` (the macOS universal `.app` bundle zipped with `ditto`), `machina-<version>-windows-amd64.exe`, and `machina-<version>-linux-amd64`. The Linux artifact cross-compiles via Docker (Linux needs CGO for the GTK/WebKit webview); macOS and Windows builds never use Docker. See [ARCHITECTURE.md](ARCHITECTURE.md) for the one-time Docker setup and the full release process (tagging, the draft GitHub release, and Homebrew tap publishing).
