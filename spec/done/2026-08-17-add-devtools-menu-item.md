# Add DevTools menu item (dev builds)

Status: done
Created: 2026-08-17

## Context

The Wails v3 webview has a built-in inspector ("DevTools"), but this project
never opens it: `main.go` sets no application menu, no key binding, and no
`OpenInspectorOnStartup` flag. This feature adds a menu item so the inspector
can be opened from the app's menu bar during development.

The menu item must be **dev-only** for now. A production build compiles the
DevTools code out entirely (see below), so the item is meaningless there. A
note on how to re-enable it for production is recorded at the end of this plan
for future reference, but is explicitly out of scope for this change.

### How Wails gates DevTools

Verified against `github.com/wailsapp/wails/v3 v3.0.0-beta.8` (the version in
`go.mod`). Every piece of the DevTools path is behind Go build constraints:

| Piece | Dev build constraint | Production (no tag) |
| --- | --- | --- |
| `application.NewOpenDevToolsMenuItem()` | `!production \|\| devtools` | returns `nil` |
| `openDevTools()` (macOS/Windows/Linux impl) | `... (!production \|\| devtools)` | no-op |
| `enableDevTools()` (actually turns it on) | `... (!production \|\| devtools)` | disables it |

The dev build (`wails3 task dev`, i.e. `wails3 build DEV=true`) does **not**
set the `production` tag, so all of the above is compiled in and functional.
The production build (`wails3 build`, i.e. `-tags production`) compiles it out.

### Key decisions and rejected alternatives

- **Use `application.NewOpenDevToolsMenuItem()`** rather than hand-rolling a
  `NewMenuItem(...).OnClick(...)`. The helper is already wired to
  `Window.Current().OpenDevTools()` and ships the accelerator
  `Alt+Command+I` (resolves to `Option+Cmd+I` on macOS, `Ctrl+Alt+I` on
  Windows/Linux). Rejected: a custom item would duplicate that logic and its
  accelerator for no benefit.
- **Set the item as the application menu via `app.Menu.Set(menu)`** rather than
  `app.Window.NewWithOptions(...).SetMenu(...)`. The application menu is the
  idiomatic place for a global "Open Developer Tools" action and is what the
  Wails default `View` menu uses. Rejected: a window-specific menu is
  unnecessary for a single-window app and would not survive future multi-window
  use.
- **Dev-only, no `devtools` build tag.** Rejected: shipping the inspector in a
  production binary is an unnecessary attack-surface increase (anyone running
  the app could inspect/execute against the webview). Deferred, not ruled out —
  see "Enabling DevTools in production (future)" below.

## Constraints

- Do not change the `production` build path. The menu item must simply not
  appear (or be a no-op) in a production build; the existing
  `NewOpenDevToolsMenuItem()` already returns `nil` there, which is the desired
  behavior.
- Do not add the `devtools` build tag to any Taskfile or build command in this
  change.
- Keep `main.go`'s existing window options and app options intact; only add the
  menu setup.
- Follow the existing code style (single `main()` function, no extra packages).

## Plan

- [x] Step 1 — Add the DevTools menu item to `main.go`

  In `main.go`, after the window is created (after the
  `app.Window.NewWithOptions(...)` call) and before `app.Run()`, add:

  ```go
  // Open the webview inspector from the app menu (dev builds only; the
  // production build compiles NewOpenDevToolsMenuItem to nil).
  menu := app.NewMenu()
  menu.Add(application.NewOpenDevToolsMenuItem())
  app.Menu.Set(menu)
  ```

  Verifiable outcome: `main.go` compiles, and running the dev app shows an
  "Open Developer Tools" item in the application menu (macOS menu bar).

- [x] Step 2 — Record the production note in `README.md`

  Add a short subsection under "Dev Workflow" (or a new "Developer tools"
  section) documenting:

  - The menu item is dev-only and its accelerator (`Option+Cmd+I` on macOS,
    `Ctrl+Alt+I` on Windows/Linux).
  - How to re-enable DevTools in a production build later: build with the
    `devtools` tag alongside `production` (e.g. `wails3 build -tags devtools`,
    which the Taskfiles thread through as `EXTRA_TAGS`), which recompiles
    `NewOpenDevToolsMenuItem()` and `openDevTools()` back in.

  Verifiable outcome: `README.md` documents the dev menu item and the
  production re-enable path.

## Validation

```sh
# Build the dev binary (no `production` tag) and confirm it compiles.
wails3 build DEV=true

# Confirm the production build still compiles (menu item is a nil no-op there).
wails3 build
```

Manual checks:

- Run `wails3 task dev`; the app window opens with an "Open Developer Tools"
  item in the application menu. Selecting it (or pressing `Option+Cmd+I` on
  macOS) opens the webview inspector.
- Run the production binary (`./bin/machina`); the menu item is absent and no
  inspector is available.

## Deviations & notes

- **Step 1 snippet did not compile.** The plan proposed
  `menu.Add(application.NewOpenDevToolsMenuItem())`, but in Wails v3 beta.8
  `Menu.Add` takes a `label string`, not a `*MenuItem`, and there is no public
  method to append an existing `*MenuItem` to a `*Menu`.
  Implemented the idiomatic equivalent instead:
  `menu.AddRole(application.OpenDevTools)`, which is exactly how Wails wires the
  DevTools item internally (`roles_dev.go` calls `viewMenu.AddRole(OpenDevTools)`
  → `NewRole(OpenDevTools)` → `NewOpenDevToolsMenuItem()`). This preserves the
  same label ("Open Developer Tools"), accelerator, `OnClick` behaviour, and
  the dev-only gating, so all constraints still hold.

- **Second fix: item wasn't visible on macOS.** Adding `OpenDevTools` as a flat
  root-level menu item rendered nothing visible in the macOS menu bar. On macOS
  the menu bar's top-level entries must be submenus, so the item is now nested
  under a "View" submenu (`menu.AddSubmenu("View").AddRole(...)`), mirroring
  where Wails itself places the role in `NewViewMenu()`.

- **Third fix: the app menu showed "My Product" instead of "View".** Because
  the menu had only one top-level item (the "View" submenu), macOS treated it as
  the application menu and labeled it with the app name (`CFBundleName`), which
  is the placeholder "My Product" from `build/config.yml`. Added the `AppMenu`
  role as the first top-level menu so the View menu keeps its own label.

---

## Enabling DevTools in production (future)

Not part of this change; recorded so it can be picked up later without
re-deriving the mechanism.

To ship the inspector in a production build, two things are required:

1. The menu item must be non-nil in production. `NewOpenDevToolsMenuItem()` is
   compiled to `nil` under `production && !devtools`, so the build must include
   the `devtools` tag.
2. The underlying `openDevTools()` / `enableDevTools()` implementations are
   also compiled out under `production && !devtools`, so the same `devtools`
   tag re-enables them.

Concretely, build with `production,devtools`:

```sh
wails3 build -tags devtools
```

The Taskfiles already thread `EXTRA_TAGS` into the `-tags` flag, so this maps
to `-tags production,devtools`. Consider adding a dedicated task (e.g.
`wails3 task build:debug`) if this becomes a recurring need.

Security note: this ships a fully functional inspector in the production
binary, so anyone running the app can open DevTools and inspect/execute against
the webview. Prefer gating it behind an env var or a dedicated debug build
rather than always-on `devtools` if it is only needed for internal diagnostics.