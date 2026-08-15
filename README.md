# mozey/machina

Cross-platform typing tutor inspired by [stamina](https://typingsoft.com/stamina.htm), specifically the [alternative finger positioning](https://typingsoft.com/typing.htm)

My motivation for doing this project is partly to learn the underlying technologies as described in [ARCHITECTURE.md](ARCHITECTURE.md), and to practise developing with artificial intelligence. See [AGENTS.md](AGENTS.md) and [spec dir](spec/)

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

# Verify: the window opens and shows the schema version, and machina.db
# is created next to the binary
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

Run the frontend unit tests:

```sh
cd frontend
deno task test
```
