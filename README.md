# mozey/machina

Cross-platform typing tutor inspired by [stamina](https://typingsoft.com/stamina.htm), specifically the [alternative finger positioning](https://typingsoft.com/typing.htm)

My motivation for doing this project is partly to learn the underlying technologies as described in [ARCHITECTURE.md](ARCHITECTURE.md), and to practise developing with artificial intelligence: each feature is planned as a self-contained markdown spec in [spec/](spec/) — context, design decisions, verifiable steps, validation commands — then handed off to an AI agent in a fresh session to implement. Completed specs are archived in [spec/done/](spec/done/); the conventions for this workflow (planning, spec lifecycle, roadmap sync, handoff prompt) are defined in my global agent instructions.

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
# next to the binary. The SQLite schema version is shown on the Stats page
# (macOS menu bar: Navigate -> Stats).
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
| Node bindings generated via `wails3 generate bindings` | same command, but consumed as Deno imports (`frontend/bindings/`) |
| Vite config lives in `vite.config.js`/`.ts` | `frontend/vite.config.ts`, loaded by Deno |

Key points:

- There is **no `npm` / `npx` / `node`** in any workflow; use `deno task`.
- Frontend scripts/tasks are defined in `frontend/deno.json`, not `package.json`.
- The native app is still launched with `wails3 task dev`, which internally runs
  the Deno-based Vite dev server.
- See `build/Taskfile.yml` for how `install:frontend:deps`, `build:frontend`,
  and `dev:frontend` dispatch to the Deno runner.
