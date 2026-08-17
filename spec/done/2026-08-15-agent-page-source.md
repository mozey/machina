# Agent page-source bridge (dev-mode DOM + error introspection)

Status: done
Created: 2026-08-15

## Context

The agent thread (Zed coding agent) needs to inspect the *live rendered UI* of
the Svelte app so it can help debug runtime errors and styling issues without
screenshots. Screenshots were explicitly rejected by the user; instead, the
agent should read the serialized DOM and captured errors as text/files.

This feature follows the typing-exercises work in
`spec/done/2026-08-15-typing-exercises.md` and continues the same Dev-mode
philosophy: the on-screen keyboard and exercise already bind `keydown` on
`window` and the app is a thin Svelte view over pure modules.

### Why a transport, not a serialization library

For a Svelte SPA the raw `index.html` is just `<div id="app"></div>`; the useful
artifact is the DOM *after* Svelte mounts, which the browser exposes natively as
`document.documentElement.outerHTML`. Serialization is therefore free — the hard
problem is **how the agent reads it out of the page**, which is transport glue
(~40–60 lines), not a third-party library.

Rejected transports:

- **`fetch` tool on an HTTP endpoint** — the agent's `fetch` converts HTML to
  Markdown, stripping the class attributes/structure needed to diagnose styling.
  Rejected.
- **Playwright/Puppeteer via CDP (`page.content()`), screenshots or DOM** — the
  user dislikes screenshots, and CDP cannot attach to the native Wails WebView
  (a macOS WebKit view, not a Chrome tab). Also Node-based and heavier than the
  Deno toolchain. Rejected.
- **Dump only reactive state (JSON), not DOM** — high signal but cannot reveal
  visual/styling regressions (a correct class can still render wrong). Rejected
  as the sole channel.

Chosen design (see below): a **dev-only Vite plugin** that injects a small
in-page snippet. The snippet observes DOM mutations and pushes the latest
`outerHTML` plus captured runtime errors to a local middleware endpoint, which
writes them to gitignored files that the agent reads with `read_file`.

### Why Vite plugin + local sink

- `wails3 task dev` serves the frontend from Vite at `http://127.0.0.1:9245`
  (see `build/config.yml` → `dev_mode` → `common:dev:frontend`, and
  `frontend/vite.config.ts`). Both the native Wails WebView **and** a plain
  browser load the page from that same Vite dev server, so this single mechanism
  sees the real native window's state. This is the only approach that does.
- A plugin with `apply: "serve"` exists **only** during `deno task dev` and is
  compiled out of `deno task build` output. No dev code ships to production.
- No runtime third-party dependency. The plugin uses Node built-ins (`node:fs`,
  `node:path`, `node:http` types), which are already available because Vite
  itself runs under Deno's Node compatibility layer. No change to the app's
  runtime code or `deno.json` imports.

### Efficiency contract

The solution must be very light on resources:

- **No polling.** A `MutationObserver` fires only when the DOM actually changes;
  an idle page costs nothing.
- **At most one capture per second.** A debounce+throttle coalesces bursts of
  mutations (typing, transitions, Svelte re-renders) into one latest-state POST.
- **Dedup.** Skip the POST (and file write) when the serialized HTML is
  unchanged since the last capture.
- **Small payload.** The app's live DOM is a few KB; Svelte scoped styles are
  small and the Tailwind/daisyUI CSS stays in external `<link>`s.
- **Loopback only.** The endpoint is local; no network beyond the dev server.

### Two channels (both in scope from the start)

1. **DOM source** (`page-source.html`) — covers styling/layout and Vite's
   compile-error overlay (which renders into the DOM).
2. **Runtime errors** (`page-errors.json`) — covers `window.onerror`,
   `unhandledrejection`, and `console.error`, which are *not* present in the DOM
   and would otherwise be invisible to `outerHTML` alone.

## Constraints

- Dev-only: the plugin uses `apply: "serve"` and must never appear in the
  production build.
- No runtime third-party dependencies. The bridge is Node built-ins + the Vite
  plugin API (both already part of the existing Deno/Vite dev setup).
- No Node.js CLI or `npm`; keep using Deno (`deno task dev`/`build`).
- The injected snippet must work in both the native Wails WebView and a plain
  browser, since both load from the Vite dev server.
- Only `127.0.0.1` (the dev server) is involved; no external network.
- Do not modify app runtime modules (`App.svelte`, `main.ts`, exercise/keyboard
  code) or hand-edit `index.html`; the snippet is injected by the plugin's
  `transformIndexHtml`.
- Respect the existing project conventions: separate `.ts` module, gitignored
  output dir, plan-driven, no commit/staging by the agent.

## Plan

- [x] Step 1 — Create `frontend/vite/agent-source-plugin.ts`. Export
  `agentSourcePlugin(): Plugin` with:
  - `name: "agent-source"` and `apply: "serve"`.
  - `configureServer(server)` that registers two `POST` middlewares:
    - `/__agent/page-source` — reads the raw text body and writes it to
      `path.join(server.config.root, ".agent", "page-source.html")`.
    - `/__agent/page-errors` — reads the raw text body and writes it to
      `path.join(server.config.root, ".agent", "page-errors.json")`.
    - Each handler: reject non-`POST` with `405`; `mkdir(dir, { recursive: true })`
      before writing; write UTF-8 text; respond `204` on success and `500` on
      error. Read the request body with a small `IncomingMessage` collector
      (chunked Buffer concat).
  - `transformIndexHtml()` that injects the in-page snippet as an inline
    `type="module"` script with `injectTo: "head-prepend"`.
  - The snippet (a string constant) must implement exactly:
    - A reusable `debouncedThrottle(fn, 1000)` that coalesces calls to at most
      one invocation/second (trailing edge), with an immediate first call.
    - DOM capture: `MutationObserver` on `document.documentElement` with
      `{ subtree: true, childList: true, attributes: true, characterData: true }`;
      on mutation schedule a capture that computes
      `document.documentElement.outerHTML`, skips when unchanged, and `POST`s it
      to `/__agent/page-source` with `Content-Type: text/plain;charset=utf-8`.
      Also schedule an initial capture on load.
    - Error capture: `window.addEventListener("error", …)` and
      `"unhandledrejection"`, plus a `console.error` override (calling the
      original afterward). Collect entries as `{ kind, message, … }` with a
      timestamp, cap the in-memory list at 200 entries, and `POST` the JSON array
      to `/__agent/page-errors` on the same 1/sec throttle. Format arbitrary
      values safely (stringify, or `String(...)`; use `error.stack ?? error.message`
      for `Error` instances).
    - All `fetch` calls swallow failures (`.catch(() => {})`) so the snippet is
      inert when the endpoint isn't present.
  - Keep the snippet string self-contained (no imports) and clearly separated
    from the plugin plumbing.

- [x] Step 2 — Wire the plugin into `frontend/vite.config.ts`. Import
  `agentSourcePlugin` from `./vite/agent-source-plugin.ts` and add it to the
  `plugins` array (position is not critical; add it after the existing Svelte /
  Tailwind / Wails plugins). Do not change the existing server config.

- [x] Step 3 — Ignore the output dir. Add a `frontend/.agent/` entry to
  `.gitignore` (root). Do not commit or stage anything.

- [x] Step 4 — Verify in the running dev app (see Validation).

## Validation

```sh
# from $PRO_PATH/machina
cd frontend && deno task build
```

Expected: production build completes without errors, and the injected snippet /
agent endpoints are **not** present in `frontend/dist/` (confirms `apply: "serve"`
excluded the plugin from the build).

Then run the dev server and exercise the bridge:

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Expected (manual):

- With the app open, `frontend/.agent/page-source.html` appears and contains the
  rendered DOM (searchable for `id="app"` plus the exercise/keyboard markup and
  Tailwind/daisyUI class names), not the empty `index.html` shell.
- Typing in the exercise updates `page-source.html` (a correct/incorrect/current
  span's class changes are reflected) with at most one update per second.
- Triggering an error (e.g. a temporary `console.error` in the console, or a
  Vite compile error) produces `frontend/.agent/page-errors.json` with a matching
  `kind` and `message`.
- The snippet is inert when the endpoint is absent (opening a production build
  or a file outside the dev server does not throw).

A lightweight endpoint-only smoke test (no browser needed) while the dev server
is running:

```sh
curl -s -X POST http://127.0.0.1:9245/__agent/page-source \
  -H 'Content-Type: text/plain' --data-binary '<html>probe</html>'
# then confirm frontend/.agent/page-source.html contains "probe"
```

## Deviations & notes

- `deno check` (not part of the build/validation workflow) reports missing
  `node:*` / `@types/node` type declarations for the plugin and for
  `vite.config.ts`. This is pre-existing to the repo's Deno setup (Vite's own
  `dist/node/index.d.ts` also needs `@types/node`, which is deliberately not a
  project dependency per the plan's "no runtime third-party dependencies"
  constraint). `deno task build` (esbuild) does not type-check, so this does not
  affect the build. Left as-is.
- Validated with `deno task build` (succeeds; no `__agent` / `MutationObserver` /
  snippet traces in `dist/`) and the endpoint-only curl smoke test (POST returns
  `204` and writes `frontend/.agent/page-source.html`; GET returns `405`).

- **Transport fix (deviation from plan).** The plan assumed the native WebView
  loads from `http://127.0.0.1:9245`; it actually loads from a
  `wails://localhost:9245` custom scheme that Wails proxies to the Vite dev
  server. A relative `fetch("/__agent/...")` resolved against that scheme and the
  Wails proxy **dropped the POST body** (headers arrived intact, body was empty
  — verified via a temporary `debug.log` middleware that logged
  `content-length=0`). The snippet now POSTs to an absolute loopback URL
  `http://127.0.0.1:9245/__agent/...`) built from the resolved Vite server
  host/port at plugin configure time, bypassing the proxy. A plain browser is
  unaffected (same origin). This is the reason the earlier manual validation saw
  a 0-byte `page-source.html`.
- **Error-channel CORS fix.** The cross-origin POST (`wails://` → `http://127.0.0.1`)
  means the error channel's original `application/json` content type triggered a
  CORS preflight (`OPTIONS`) that the middleware does not answer, so the POST was
  silently dropped. The snippet now posts the JSON body with `text/plain` (a CORS
  "simple" content type, so no preflight); the middleware treats both channels as
  raw text anyway. The DOM channel was unaffected because `text/plain` is already
  a simple type.

### Alternatives considered (open-source survey)

Surveyed the npm registry for existing libraries before/while implementing.
No single library does the end-to-end job (capture rendered DOM + console
output → periodically write to a local file); that transport is inherently
project-specific glue. Each half exists separately:

- **rrweb / rrweb-snapshot** (~10M downloads/mo, MIT, actively maintained via
  Amplitude/Mixpanel/Sentry/NewRelic forks) — the dominant DOM serializer. Its
  `snapshot(document)` produces a structured replay-oriented node tree that
  additionally captures canvas, shadow DOM, iframes, input `.value`s, and scroll
  position — fidelity `outerHTML` lacks. But it is a real runtime dependency (and
  deps) to inject, and its output is a normalized tree, not greppable HTML with
  `class` attributes — worse for diagnosing styling/layout regressions. Rejected
  as unnecessary for this app.
- **`dom-serialize` / `w3c-xmlserializer`** — lighter Node/jsdom-oriented
  "DOM → string" helpers; reimplement `outerHTML`/`XMLSerializer` and add nothing
  over the browser's native serialization. Rejected.
- **`capture-console`** — Node.js stdio interception, not browser. Not applicable.
- **Full RUM SDKs** (Sentry, LogRocket, Datadog RUM, rrweb's own recorder) — the
  only places that capture browser console/errors well, but all stream to a cloud
  backend over the network; heavy dependencies and the opposite of a loopback
  file sink. Rejected.

Conclusion: the hand-rolled plugin matches the plan's no-NPM/Deno constraints and
this app's needs; `outerHTML` is sufficient because the exercise renders typing
state as `class` changes on `<span>`s (not input values).

### Follow-up: input value reflection (deferred)

`document.documentElement.outerHTML` does **not** reflect `<input>`/`<textarea>`
`.value` (it's a property, not an attribute), nor canvas contents. The current
UI does not use form inputs for the typing state (Exercise.svelte renders
`<span>` class changes), so this is not needed today. If the app later adds
editable inputs whose values the agent must inspect, revisit: either adopt
`rrweb-snapshot` for input-value fidelity, or (cheaper) add a small step to the
snippet that copies live `.value`s into a `data-*` attribute before serializing.
