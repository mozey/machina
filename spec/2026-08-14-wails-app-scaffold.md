# Runnable Wails app scaffold (no Node/npm)

Status: draft
Created: 2026-08-14

## Context

Machina is a cross-platform typing tutor (see `README.md` and `ARCHITECTURE.md`).
Before any feature work (the on-screen keyboard, the exercise engine) can be
wired up, the project needs a runnable desktop app skeleton: a Go backend, a
Svelte 5 frontend, a frontend build pipeline, and a SQLite store, all produced
as a single Go binary by Wails.

The stack is fixed by `ARCHITECTURE.md`:

- Go single binary
- [Wails](https://wails.io/) for cross-platform desktop
- [Svelte](https://svelte.dev/) 5 + TypeScript
- [Tailwind CSS](https://tailwindcss.com/) + [daisyUI](https://daisyui.com/)
- [Deno](https://deno.com/) + [esbuild](https://esbuild.github.io/) to build the
  Svelte app — **no Node.js or npm anywhere**
- [SQLite](https://www.sqlite.org/) stored in `machina.db`, created next to the
  executable

### Key decisions and rejected alternatives

- **Wails v3 (beta) over v2.** v3 is the actively-documented, current direction
  (v2 docs are now gated behind a legacy version dropdown). v3 swaps `wails.json`
  for a **Taskfile**-driven build system (`wails3 task`, `Taskfile.yml`,
  `build/config.yml`) and a cleaner `wails3` CLI. Rejected v2: it is the legacy
  path and would leave us migrating shortly after scaffolding.
- **Deno + esbuild + Tailwind standalone, no npm/Vite.** Wails treats the
  frontend as a black box that must emit a static bundle to `frontend/dist/`; it
  does not require Node. The default `svelte` template ships `package.json` +
  Vite, which we replace. Rejected npm/Vite: violates the no-Node constraint.
- **Dev mode = esbuild watch + static serve, production-first.** Chosen over
  Vite HMR (which would require Node). There is no Svelte HMR; a frontend change
  triggers a rebuild + webview reload. See Deviations & notes for the exact
  dev-mode mechanism and a fallback.
- **`modernc.org/sqlite` (pure Go) over `mattn/go-sqlite3`.** Rejected CGO:
  `mattn/go-sqlite3` requires a C toolchain and breaks the "single static binary,
  cross-compile from one host" story. We only need basic SQLite features.
- **Svelte 5 (latest), compiled with `npm:svelte/compiler` in Deno.** The
  compiler is a build-time dependency fetched by Deno via the `npm:` protocol —
  this is not a Node toolchain, only a JS library Deno imports.
- **Wails-generated bindings import `/wails/runtime.js`** (a root-relative URL
  served by Wails at runtime), so esbuild must leave that specifier external
  rather than try to bundle it. No `@wailsio/runtime` npm package is needed for
  basic service calls.
- **Go module path `machina`.** Local, unpublished; adjust later if the project
  is hosted.

### Relationship to the on-screen keyboard plan

`spec/2026-08-14-onscreen-keyboard.md` is still `draft` and unimplemented. It
also scaffolds `frontend/` (`frontend/deno.json`, `frontend/src/lib/keyboard/`).
This plan establishes the runnable app and the real `frontend/deno.json`; that
deno.json keeps a `test` task (`deno test --allow-read`) so the keyboard plan's
Step 1 merges cleanly. **Implement this scaffold first**, then the keyboard plan
drops its modules under `frontend/src/lib/keyboard/`.

## Constraints

- No Node.js or npm in any build or dev path. Frontend tooling is Deno + esbuild
  + the Tailwind standalone binary + daisyUI's `.mjs` plugin.
- Wails v3, Svelte 5, Tailwind v4, daisyUI v5.
- `modernc.org/sqlite`, CGO disabled. SQLite file is `machina.db` next to the
  executable.
- Single Go binary; frontend assets embedded via `//go:embed all:frontend/dist`.
- Never hand-edit `frontend/bindings/` (regenerated on every build).
- Target OSes from the start: macOS (dev host), Windows, Linux.
- Do not overwrite the existing `README.md`, `ARCHITECTURE.md`, `AGENTS.md`,
  `LICENSE`, or anything under `spec/`, `.agents/`, `_excluded/`.

## Plan

### Step 1 — Scaffold the Wails v3 project and copy it in

Run the scaffold into a temporary directory, then copy the generated files into
`machina/` without touching the pre-existing docs.

```sh
wails3 init -n machina -t svelte -mod machina -d /tmp/machina-scaffold
```

Copy into `machina/`: `main.go`, `greetservice.go`, `go.mod`, `go.sum` (if
present), `Taskfile.yml`, `build/`, and `frontend/`. Do **not** copy the
template's `README.md` or `.gitignore`; the existing `README.md` stays and
`.gitignore` is created in Step 7.

Verify: `wails3 task --list` lists the build/package/dev/run tasks.

### Step 2 — Replace the Node frontend tooling with `frontend/deno.json`

Delete `frontend/package.json`, `frontend/package-lock.json` (if present),
`frontend/node_modules/` (if present), `frontend/vite.config.ts`, and
`frontend/tsconfig.json`.

Create `frontend/deno.json` with tasks:

```json
{
  "tasks": {
    "build": "deno run -A build.ts",
    "dev": "deno run -A build.ts --serve",
    "test": "deno test --allow-read"
  }
}
```

`test` intentionally matches the on-screen keyboard plan so its `deno test`
workflow keeps working. (`-A` is acceptable here: `build.ts` is a trusted local
script that runs the Tailwind binary and esbuild.)

Verify: `cd frontend && deno task --list` shows `build`, `dev`, `test`.

### Step 3 — Svelte 5 source + esbuild build script

Create the minimal frontend that proves the whole stack end-to-end:

- `frontend/src/main.ts` — mounts `App.svelte` into `#app`.
- `frontend/src/App.svelte` — renders the app title and, on mount, calls a Go
  service (`AppService.SchemaVersion()`) and displays the returned string. This
  proves Svelte → bindings → Go → SQLite → UI.
- `frontend/index.html` — `<html><body><div id="app"></div>` plus `<script
  type="module" src="./main.js">` and `<link rel="stylesheet"
  href="./index.css">`.
- `frontend/build.ts` — bundles `src/main.ts` with esbuild using a small Svelte
  plugin. The plugin calls `compile(source, { filename, generate: "client",
  dev, css: "external" })` from `npm:svelte@^5/compiler`, returns `js.code` as
  the module, collects each component's `css.code`, and writes the concatenated
  CSS to `dist/svelte.css`. Import esbuild as `npm:esbuild@^0.24`. Set
  `platform: "browser"` and `external: ["/wails/runtime.js"]` so the
  Wails-served runtime import is left alone. Finally copy `index.html` into
  `dist/`.

Sketch of the plugin (illustrative only):

```ts
import * as esbuild from "npm:esbuild@^0.24";
import { compile } from "npm:svelte@^5/compiler";

const cssByPath = new Map<string, string>();
const sveltePlugin = {
  name: "svelte",
  setup(build: esbuild.PluginBuild) {
    build.onLoad({ filter: /\.svelte$/ }, (args) => {
      const source = Deno.readTextFileSync(args.path);
      const { js, css } = compile(source, {
        filename: args.path,
        generate: "client",
        dev: isDev,
        css: "external",
      });
      if (css?.code) cssByPath.set(args.path, css.code);
      return { contents: js.code, loader: "js", watchFiles: [args.path] };
    });
  },
};
```

Verify: `cd frontend && deno task build` succeeds and produces
`frontend/dist/index.html`, `frontend/dist/main.js`, and
`frontend/dist/svelte.css`.

### Step 4 — Tailwind standalone + daisyUI CSS pipeline

Add a Deno script `frontend/scripts/fetch-css-tools.ts` that, once, downloads
into `frontend/.tools/`:

- the Tailwind **standalone** binary for the host OS/arch (use `Deno.build.os`
  and `Deno.build.arch` to pick the right asset from
  `github.com/tailwindlabs/tailwindcss/releases`), pinned to a specific Tailwind
  v4 version;
- `daisyui.mjs` and `daisyui-theme.mjs` from
  `github.com/saadeghi/daisyui/releases`, pinned to a specific daisyUI v5
  version.

Pin exact versions in the script (do not use `latest`) for reproducible builds,
and record the chosen versions in Deviations & notes.

Create `frontend/src/styles/input.css`:

```css
@import "tailwindcss";
@source "../**/*.{svelte,ts,html}";
@source not "./.tools/*";
@source not "./daisyui{,*}.mjs";
@plugin "./.tools/daisyui.mjs";
```

Wire the CSS build into `build.ts` (and the `--serve`/watch path): invoke the
downloaded Tailwind binary as `./.tools/tailwindcss -i src/styles/input.css -o
dist/index.css` (from `frontend/`) before/alongside the esbuild bundle. `build.ts`
should run `scripts/fetch-css-tools.ts` first if `.tools/` is missing.

Verify: after `deno task build`, `frontend/dist/index.css` exists and contains a
compiled daisyUI class rule (e.g. `grep -c '\.btn' frontend/dist/index.css` is
non-zero).

### Step 5 — Point the Wails Taskfile at Deno instead of npm/Vite

Edit `build/Taskfile.yml` (the common Taskfile) so the frontend-related tasks
use Deno. Locate the generated `install:frontend:deps`, `build:frontend`, and
`dev:frontend` tasks (names may vary slightly in the svelte template) and
replace their `npm`/`vite` commands:

- deps/install → `cd frontend && deno run -A scripts/fetch-css-tools.ts` (or a
  no-op if already fetched) and `deno cache build.ts`.
- build → `cd frontend && deno task build`.
- dev → `cd frontend && deno task dev` (esbuild serve; see Step 8 / Deviations).

In `build/config.yml`, update `dev_mode.executes` so the frontend steps call the
Deno tasks above instead of `npm install` / Vite, and keep the `go mod tidy`,
`wails3 task build`, and `wails3 task run` steps.

Verify: `wails3 build` now invokes the Deno/esbuild/Tailwind frontend build
rather than npm (confirm no `npm`/`vite` invocation appears in its output).

### Step 6 — Go backend: SQLite store + a service method + embed

Add the dependency: `go get modernc.org/sqlite`.

Create `db.go` (package `main`):

```go
type Store struct{ db *sql.DB }

func OpenStore() (*Store, error) {
    exe, err := os.Executable()
    // db path: filepath.Join(filepath.Dir(exe), "machina.db")
    // sql.Open("sqlite", path) with blank import _ "modernc.org/sqlite"
    // CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)
    // INSERT OR IGNORE INTO meta (key, value) VALUES ('schema_version', '1')
}

func (s *Store) Close() error { return s.db.Close() }
```

Add a service (replace or augment `greetservice.go`):

```go
type AppService struct{ store *Store }

// SchemaVersion returns the stored schema version string.
func (a *AppService) SchemaVersion() (string, error) { /* SELECT value ... */ }
```

In `main.go`:

- Confirm the asset handler embeds the built frontend:
  `//go:embed all:frontend/dist` + `application.AssetFileServerFS(assets)`.
- Open the store at startup, register
  `application.NewService(&AppService{store: store})`, and (optionally) close the
  store on app shutdown via the Wails v3 lifecycle hook.
- Add `frontend/dist/.gitkeep` so `go build`/`go vet` succeed on a fresh
  checkout before the frontend has been built (the embed target must exist and
  be non-empty).

Verify: `wails3 build` succeeds and emits `bin/machina` (macOS/Linux) or
`bin/machina.exe` (Windows). Running the binary creates `bin/machina.db` (next
to the executable) and the UI displays the value returned by
`AppService.SchemaVersion()`.

### Step 7 — `.gitignore`

Create `machina/.gitignore` covering generated artifacts:

```
bin/
.task/
frontend/dist/
frontend/bindings/
frontend/.tools/
node_modules/
machina.db
*.db-wal
*.db-shm
```

Keep `frontend/dist/.gitkeep` tracked (force-add it if necessary, e.g.
`git add -f frontend/dist/.gitkeep`), since the embed target must exist in a
fresh clone.

Verify: `git --no-optional-locks status` shows no generated files under `bin/`,
`frontend/dist/`, `frontend/bindings/`, or `frontend/.tools/`.

### Step 8 — End-to-end smoke test + dev mode

Production: `wails3 build`, then run `bin/machina`. Confirm the window opens,
daisyUI styling is applied, the Go service call renders a value, and
`machina.db` appears next to the binary.

Dev (best-effort; see Deviations & notes): `wails3 dev`. `frontend:dev:build`
runs `deno task dev`, which uses esbuild's watch/serve mode bound to
`127.0.0.1:9245` (the `WAILS_VITE_PORT` default) serving `frontend/dist/`, with
the Tailwind binary in `--watch`. Confirm a frontend edit triggers a rebuild and
webview reload. If `wails3 dev` cannot cleanly point the webview at the esbuild
server, fall back to the documented browser flow: develop the UI at
`http://localhost:9245` and use `wails3 build` + run for full integration.

## Validation

```sh
# toolchain (from anywhere)
go version
deno --version
wails3 version

# frontend build (from machina/frontend)
deno task build

# frontend tests (from machina/frontend) — passes trivially once the
# on-screen-keyboard plan's tests land; empty test tree is also a pass
deno task test

# full app build (from machina/)
wails3 build

# run (from machina/)
./bin/machina          # macOS/Linux; bin/machina.exe on Windows
```

Expected:

- `deno task build` produces `frontend/dist/{index.html,main.js,index.css,svelte.css}`.
- `wails3 build` produces a single native binary under `bin/` with no npm/vite
  invocation in its output.
- Running the binary opens a window, applies Tailwind/daisyUI styles, displays
  the value returned by `AppService.SchemaVersion()`, and creates `machina.db`
  next to the executable.

Manual checks:

- A daisyUI element (e.g. `<button class="btn btn-primary">`) is visibly styled.
- The displayed schema version matches `schema_version` in `machina.db`
  (`sqlite3 machina.db 'select value from meta where key="schema_version"'`).
- Deleting `machina.db` and re-running recreates it.
- `wails3 dev` (or the browser fallback) reloads the UI after a `.svelte` edit.

## Deviations & notes

(The implementing agent appends here: what changed relative to the plan and why.
Empty at planning time.)
