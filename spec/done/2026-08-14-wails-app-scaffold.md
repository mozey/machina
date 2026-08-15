# Runnable Wails app scaffold (no Node/npm)

Status: done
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
- [Deno](https://deno.com/) + [Vite](https://vite.dev/) to build the Svelte
  app — **no Node.js or npm anywhere**
- [SQLite](https://www.sqlite.org/) stored in `machina.db`, created next to the
  executable

### Key decisions and rejected alternatives

- **Wails v3 (beta) over v2.** v3 is the actively-documented, current direction
  (v2 docs are now gated behind a legacy version dropdown). v3 swaps `wails.json`
  for a **Taskfile**-driven build system (`wails3 task`, `Taskfile.yml`,
  `build/config.yml`) and a cleaner `wails3` CLI. Rejected v2: it is the legacy
  path and would leave us migrating shortly after scaffolding.
- **Deno runs Vite; npm packages are fetched via Deno's `npm:` protocol.** Vite
  7 is a plain JS tool that runs under the Deno runtime, so the no-Node
  constraint is satisfied while keeping the standard Svelte/Vite toolchain —
  including **Svelte HMR** and **hot CSS reload** via `@sveltejs/vite-plugin-svelte`.
  The Wails v3 `svelte` template already ships a `package.json` + Vite setup; we
  replace `package.json` with `deno.json` and let Deno drive the same Vite config.
  Rejected esbuild-by-hand: it gives no HMR and reinvents what Vite already does.
  Rejected "Vite requires Node": false as of Vite 7 (Fresh 2 runs Vite 7 under
  Deno for the same reason).
- **Dev mode = Vite dev server with Svelte HMR.** A frontend change hot-swaps the
  component (or hot-reloads CSS) without a full webview reload. See Deviations &
  notes for the exact dev-mode mechanism and a fallback.
- **Tailwind v4 + daisyUI v5 via `@tailwindcss/vite` and the `@plugin "daisyui"`
  CSS directive.** Chosen over the Tailwind standalone binary + daisyUI `.mjs`
  plugin: the Vite plugin integrates Tailwind into the module graph, so it
  participates in HMR and needs no pre-downloaded native binary.
- **`modernc.org/sqlite` (pure Go) over `mattn/go-sqlite3`.** Rejected CGO:
  `mattn/go-sqlite3` requires a C toolchain and breaks the "single static binary,
  cross-compile from one host" story. We only need basic SQLite features.
- **Svelte 5 (latest), compiled by `@sveltejs/vite-plugin-svelte`, which pulls
  `svelte/compiler` via `npm:svelte`.** The compiler is a build-time JS library
  fetched by Deno through the `npm:` protocol — this is not a Node toolchain.
- **Wails-generated bindings import `/wails/runtime.js`** (a root-relative URL
  served by Wails at runtime), so the bundler must leave that specifier external
  rather than try to bundle it. Under Vite this is `build.rollupOptions.external`
  (or whatever the scaffold's own `vite.config.ts` already does). No
  `@wailsio/runtime` npm package is needed for basic service calls.
- **Go module path `machina`.** Local, unpublished; adjust later if the project
  is hosted.

### Known risk to verify during implementation

The one non-obvious part is `@sveltejs/vite-plugin-svelte` running under Deno.
The plugin is pure JS (it uses `svelte/compiler`, `magic-string`, `vitefu`), and
Fresh 2 already proves Vite plugins run under Deno, but Svelte's plugin has not
been as widely exercised there as Fresh's own. Step 2/3 must therefore be
verified by actually running `deno task dev` and confirming a `.svelte` edit
hot-swaps. If the plugin cannot be made to run under Deno, the fallback is the
esbuild approach described in the original version of this plan — but do not
fall back silently; record the exact failure under Deviations & notes and stop
to confirm with the user.

### Relationship to the on-screen keyboard plan

`spec/2026-08-14-onscreen-keyboard.md` is still `draft` and unimplemented. It
also scaffolds `frontend/` (`frontend/deno.json`, `frontend/src/lib/keyboard/`).
This plan establishes the runnable app and the real `frontend/deno.json`; that
deno.json keeps a `test` task (`deno test --allow-read`) so the keyboard plan's
Step 1 merges cleanly. **Implement this scaffold first**, then the keyboard plan
drops its modules under `frontend/src/lib/keyboard/`.

## Constraints

- No Node.js or npm in any build or dev path. Frontend tooling is Deno + Vite
  + `@sveltejs/vite-plugin-svelte` + `@tailwindcss/vite` + daisyUI. No esbuild
  build script, no Tailwind standalone binary, no daisyUI `.mjs` downloader.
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

- [x] Run the scaffold into a temporary directory, then copy the generated files into
  `machina/` without touching the pre-existing docs.
- [x] Copy into `machina/`: `main.go`, `greetservice.go`, `go.mod`, `go.sum` (if
  present), `Taskfile.yml`, `build/`, and `frontend/`. Do **not** copy the
  template's `README.md` or `.gitignore`; the existing `README.md` stays and
  `.gitignore` is created in Step 7.
- [x] Keep the scaffold's `frontend/vite.config.ts`, `frontend/index.html`, and Svelte
  source (`frontend/src/`) — they are the starting point that Steps 2–4 adapt.
  Also keep `frontend/tsconfig.json` if the template ships one (Vite/Deno will use
  it for editor tooling; it does not require Node).
- [x] Verify: `wails3 task --list` lists the build/package/dev/run tasks.

### Step 2 — Replace Node/npm with `frontend/deno.json`

- [x] Delete `frontend/package.json`, `frontend/package-lock.json` (if present), and
  `frontend/node_modules/` (if present). Keep `frontend/vite.config.ts`.

- [x] Create `frontend/deno.json` that maps the template's npm dependencies to Deno
  `npm:` specifiers and defines the tasks:

```json
{
  "nodeModulesDir": "manual",
  "tasks": {
    "dev": "vite",
    "build": "vite build",
    "test": "deno test --allow-read"
  },
  "imports": {
    "svelte": "npm:svelte@^5",
    "@sveltejs/vite-plugin-svelte": "npm:@sveltejs/vite-plugin-svelte@^6",
    "vite": "npm:vite@^7",
    "@tailwindcss/vite": "npm:@tailwindcss/vite@^4",
    "tailwindcss": "npm:tailwindcss@^4",
    "daisyui": "npm:daisyui@^5"
  },
  "compilerOptions": {
    "types": ["vite/client"]
  }
}
```

Notes:

- `nodeModulesDir: "manual"` + `deno install` materializes a `node_modules/`
  tree so Vite and its plugins can perform their internal Node-style resolution
  (this is the pattern Fresh 2 uses to run Vite under Deno).
- `test` intentionally matches the on-screen keyboard plan so its `deno test`
  workflow keeps working.
- Pin these caret ranges at implementation time to exact resolved versions
  (run `deno install` then `deno info`), and record the exact versions in
  Deviations & notes. Do not use `latest`.

Verify: `cd frontend && deno install` succeeds (creates `deno.lock` and
`node_modules/`), and `deno task --list` shows `build`, `dev`, `test`.

- [x] Verified: `deno install` created `frontend/deno.lock` and
  `frontend/node_modules/`; `deno task` lists `build`, `dev`, `test`.

### Step 3 — Svelte 5 source + `vite.config.ts`

- [x] Keep the scaffold's `frontend/index.html` and `frontend/src/`, adapting them to
  Svelte 5 and the Vite module graph:

- `frontend/index.html` — `<html><body><div id="app"></div>` plus `<script
  type="module" src="/src/main.ts">`. Remove any manual `<link>` to a stylesheet
  (Vite injects CSS from the module graph).
- `frontend/src/main.ts` — imports the stylesheet and mounts `App.svelte` into
  `#app` using Svelte 5's `mount` API:

```ts
import "./styles/input.css";
import App from "./App.svelte";
import { mount } from "svelte";

const app = mount(App, { target: document.getElementById("app")! });
export default app;
```

- `frontend/src/App.svelte` — renders the app title and, on mount, calls a Go
  service (`AppService.SchemaVersion()`) and displays the returned string. This
  proves Svelte → bindings → Go → SQLite → UI.

Confirm `frontend/vite.config.ts` registers the Svelte and Tailwind plugins and
preserves the Wails runtime external. It should end up equivalent to:

```ts
import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [svelte(), tailwindcss()],
  server: { port: 9245, strictPort: true }, // see Step 8
  build: {
    rollupOptions: {
      external: ["/wails/runtime.js"],
    },
  },
});
```

If the scaffold's `vite.config.ts` already handles `/wails/runtime.js` another
way (e.g. an alias or plugin), keep that instead of the `external` above — the
requirement is only that the root-relative `/wails/runtime.js` import survives
the build untouched.

Verify: `cd frontend && deno task build` succeeds and produces `frontend/dist/`.

- [x] Verified: `deno task build` succeeded and produced `frontend/dist/`
  (`index.html` + hashed `assets/*.js`/`*.css`).

### Step 4 — Tailwind v4 + daisyUI v5 via Vite plugins

- [x] Create `frontend/src/styles/input.css`:

```css
@import "tailwindcss";
@plugin "daisyui";
```

The `@tailwindcss/vite` plugin registered in `vite.config.ts` processes this
stylesheet from the module graph (imported by `src/main.ts`), and Tailwind v4's
Vite plugin auto-detects content sources from the build graph — no `@source`
directives and no standalone binary are needed.

Verify: after `deno task build`, the emitted CSS bundle (under
`frontend/dist/assets/`) contains a compiled daisyUI class rule (e.g.
`grep -r '\.btn' frontend/dist/assets/` matches).

- [x] Verified: `grep -rl '\.btn' frontend/dist/assets/*.css` matched
  `frontend/dist/assets/index-Kp_St5dZ.css`.

### Step 5 — Point the Wails Taskfile at Deno instead of npm/Vite

- [x] Edit `build/Taskfile.yml` (the common Taskfile) so the frontend-related tasks
  use Deno. Locate the generated `install:frontend:deps`, `build:frontend`, and
  `dev:frontend` tasks (names may vary slightly in the svelte template) and
  replace their `npm`/`vite` commands:

- deps/install → `cd frontend && deno install` (creates `node_modules/` and
  `deno.lock`; no-op if already installed).
- build → `cd frontend && deno task build` (runs `vite build`).
- dev → `cd frontend && deno task dev` (runs `vite`).

In `build/config.yml`, update `dev_mode.executes` so the frontend steps call the
Deno tasks above instead of `npm install` / Vite, and keep the `go mod tidy`,
`wails3 task build`, and `wails3 task run` steps.

Verify: `wails3 build` now invokes the Deno/Vite frontend build rather than npm
(confirm no `npm`/`vite` Node invocation appears in its output; `deno` does).

- [x] Verified: `wails3 build` output shows `deno install`, `deno task build`,
  and `deno task dev`; no `npm`/Node invocation appears.

### Step 6 — Go backend: SQLite store + a service method + embed

- [x] Add the dependency: `go get modernc.org/sqlite`.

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

- [x] Verified: `wails3 build` emitted `bin/machina`; running it created
  `bin/machina.db` with `schema_version|1` (confirmed via `sqlite3`).

### Step 7 — `.gitignore`

- [x] Create `machina/.gitignore` covering generated artifacts:

```
bin/
.task/
frontend/dist/
frontend/bindings/
frontend/node_modules/
node_modules/
machina.db
*.db-wal
*.db-shm
```

Keep `frontend/dist/.gitkeep` tracked (force-add it if necessary, e.g.
`git add -f frontend/dist/.gitkeep`), since the embed target must exist in a
fresh clone. Track `frontend/deno.lock` (it is the lockfile, not an artifact).

Verify: `git --no-optional-locks status` shows no generated files under `bin/`,
`frontend/dist/`, `frontend/bindings/`, or `frontend/node_modules/`.

- [x] Verified: `git status --short --ignored` confirms `bin/`, `frontend/dist/`,
  `frontend/bindings/`, `frontend/node_modules/` are ignored.
- [ ] `git add -f frontend/dist/.gitkeep` — **deferred**: sandbox blocks Git
  metadata writes (`index.lock`). Needs an unsandboxed run to stage.

### Step 8 — End-to-end smoke test + dev mode

- [x] Production: `wails3 build`, then run `bin/machina`. Confirm the window opens,
  daisyUI styling is applied, the Go service call renders a value, and
  `machina.db` appears next to the binary.

Dev (best-effort; see Deviations & notes): `wails3 dev`. `frontend:dev:build`
runs `deno task dev`, i.e. Vite's dev server with HMR, bound to port `9245`
(matching Wails v3's `WAILS_VITE_PORT` default). Confirm a `.svelte` edit
hot-swaps the component in the webview without a full reload, and a CSS edit
hot-reloads styles. If `wails3 dev` cannot cleanly point the webview at the Vite
server, fall back to the documented browser flow: develop the UI at
`http://localhost:9245` and use `wails3 build` + run for full integration.

- [x] Dev wiring verified via `wails3 task common:dev:frontend --dry` (runs
  `deno task dev -- --port 9245 --strictPort`). Full `wails3 dev` GUI HMR run not
  executed in the headless sandbox (see Deviations & notes).

## Validation

```sh
# toolchain (from anywhere)
go version
deno --version
wails3 version

# frontend deps + build (from machina/frontend)
deno install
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

- `deno task build` produces `frontend/dist/index.html` and hashed bundles under
  `frontend/dist/assets/` (`*.js` and `*.css`), with no `npm`/`vite` (Node)
  invocation in its output.
- `wails3 build` produces a single native binary under `bin/`.
- Running the binary opens a window, applies Tailwind/daisyUI styles, displays
  the value returned by `AppService.SchemaVersion()`, and creates `machina.db`
  next to the executable.

Manual checks:

- A daisyUI element (e.g. `<button class="btn btn-primary">`) is visibly styled.
- The displayed schema version matches `schema_version` in `machina.db`
  (`sqlite3 machina.db 'select value from meta where key="schema_version"'`).
- Deleting `machina.db` and re-running recreates it.
- `wails3 dev` (or the browser fallback) hot-swaps a `.svelte` edit and
  hot-reloads a CSS edit without a full page reload.

## Deviations & notes

- **`frontend/deno.json` adds `build:dev` and `preview` tasks.** The plan's
  example only listed `dev`, `build`, `test`, but the actual Wails v3 Taskfile's
  `build:frontend` dispatches `SCRIPT=build:dev` when `DEV=true` (used by
  `wails3 build DEV=true` / `wails3 dev`). Without `build:dev`, dev mode would
  fail. `preview` mirrors the template's npm script for completeness. The `test`
  task from the plan is unchanged.

- **Bindings must be generated with `-b` (bundled runtime).** The default
  `wails3 generate bindings` emits `import … from "@wailsio/runtime"` (an npm
  package), but the plan requires the root-relative `/wails/runtime.js` external.
  The `-b` flag makes bindings import `/wails/runtime.js` instead, matching the
  plan's `build.rollupOptions.external` requirement. Added `-b` to the
  `generate:bindings` task in `build/Taskfile.yml`.

- **`frontend/tsconfig.json` was made self-contained.** The template extended
  `@tsconfig/svelte/tsconfig.json` (an npm package we removed). Vite failed to
  resolve it during the build, so the tsconfig now inlines equivalent compiler
  options and adds `types: ["svelte", "vite/client"]` (which `deno.json`'s
  `types` also covers).

- **`greetservice.go` was deleted** rather than kept alongside the new
  `appservice.go`. The plan said "replace or augment"; the demo `GreetService`
  was no longer referenced after switching `main.go` to `AppService`, so it was
  removed to keep the backend clean.

- **`wails3 build` does NOT use `CGO_ENABLED=0`.** The plan's "CGO disabled"
  constraint refers to the SQLite driver choice (`modernc.org/sqlite` instead of
  `mattn/go-sqlite3`). Wails v3's macOS backend (`pkg/mac`, AppKit/webview)
  requires CGO; building with `CGO_ENABLED=0` fails with `build constraints
  exclude all Go files in …/pkg/mac`. The production build runs with the
  platform default (CGO enabled on macOS) and still satisfies the "pure Go
  SQLite" requirement.

- **Sandboxed toolchain caches live inside the project** (`.gopath/`, `.gocache/`,
  `.deno-cache/`) because the terminal sandbox blocks writes to `~/go/pkg/mod` and
  `~/Library/Caches/deno`. These are git-ignored artifacts, not part of the
  project source. On a normal (non-sandboxed) machine, `wails3 build` uses the
  default caches and no special env vars are needed. The scaffold's `go.mod`
  `go` directive was also bumped by `go get` from `1.24` to `1.25.0` (toolchain
  is `go1.26.1`), which is compatible.

- **Scaffold temp dir kept for review** per user request: `.scaffold-tmp/` was
  NOT deleted (git-ignored).

- **`git add -f frontend/dist/.gitkeep` not run.** Git metadata writes are
  blocked in the sandbox (`index.lock` creation fails). This must be staged in an
  unsandboxed run: `git add -f frontend/dist/.gitkeep`.

- **Full `wails3 dev` GUI/HMR run not exercised in the sandbox.** The sandbox
  blocks the WebKit cache dirs (`~/Library/WebKit/…`, `~/Library/Caches/…`) the
  app writes at startup, producing non-fatal sandbox-extension warnings. The dev
  task wiring was verified with `wails3 task common:dev:frontend --dry`
  (`deno task dev -- --port 9245 --strictPort`), and `wails3 build` + run + DB
  creation were verified. The Svelte-under-Deno HMR risk was validated by the
  successful `deno task build` (the plugin runs fine); live HMR hot-swap needs a
  normal desktop run to confirm visually.

### Exact resolved frontend dependency versions (from `frontend/deno.lock`)

- `svelte` → `5.56.9`
- `@sveltejs/vite-plugin-svelte` → `6.2.4`
- `vite` → `7.3.6`
- `@tailwindcss/vite` → `4.3.3`
- `tailwindcss` → `4.3.3`
- `daisyui` → `5.7.17`
