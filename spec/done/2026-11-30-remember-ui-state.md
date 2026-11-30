# Remember UI state across app restarts

Status: done
Created: 2026-11-30

## Context

The app always starts on the tutor page with the first lesson. The user wants startup to resume where they left off: on first run show the lessons list; if the lessons list was open when the app closed, show it again; otherwise show the page the user was on with the lesson they were working on selected. The exercise itself always starts fresh — the engine already rebuilds on lesson change (`frontend/src/lib/exercise/Exercise.svelte`), so no exercise state is persisted.

This plan builds directly on `spec/2026-11-30-lesson-catalog-and-best-results.md` (lesson catalog, `page` state in `App.svelte`, schema v2 with the `results` table, `store_test.go`). Implement it only after that plan is implemented.

### Scope decisions (from the user)

1. **Persistence route: SQLite settings table (option B).** Rejected: `localStorage` in the webview — it would introduce a second persistence mechanism and contradicts the architecture's "stores all data locally in SQLite" (`ARCHITECTURE.md`).
2. **The page is remembered generically**, including Stats: if the Stats page was open at quit, it reopens there. (User proposal accepted without objection.)
3. **First run** (no stored state) shows the lessons list. This also applies to browser mode (`deno task dev` frontend only), where the backend is unavailable and therefore no stored state exists.
4. **Invalid stored values fall back safely**: an unrecognized `page` value falls back to `"tutor"`; a `lesson_id` that no longer exists in `LESSONS` falls back to `DEFAULT_LESSON`. This keeps the app resilient when the catalog or page union changes across versions.

### Key design decisions and rejected alternatives

#### A generic key/value `settings` table, not columns per setting

Schema v3 adds `settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`. The store exposes `Settings() (map[string]string, error)` (all rows in one call) and `SetSetting(key, value string) error` (upsert). The frontend restores with a single `GetSettings()` call; missing keys simply mean "not set". Rejected: reusing the existing `meta` table — it is schema plumbing (`schema_version`), not user data. Rejected: typed per-key service methods (`GetUiPage()` etc.) — verbose for no benefit; a generic settings store is the natural foundation for future user settings.

#### Restore-then-save gating in `App.svelte`

`App.svelte` owns `page` and `selectedLessonId` (established in the catalog plan). On mount it lazily imports the binding (same pattern as `Stats.svelte`), calls `GetSettings()`, applies the values with the fallback rules above, and only then sets a `restored` flag. A `$effect` watching `page`/`selectedLessonId` persists both keys via `SetSetting` — but only while `restored` is true, so the defaults are never written over real state before the restore completes. Rejected: saving on app quit via a lifecycle hook — Wails quit ordering is not something to depend on when every change can be persisted cheaply as it happens.

#### Keys and values

`page` ∈ `"tutor" | "lessons" | "stats"` (the union in `App.svelte`), `lesson_id` is a lesson id string. Values are stored as TEXT; validation happens on restore, not on write.

## Constraints

- No runtime third-party dependencies; Deno + Vite toolchain only (see README for the non-standard workflows).
- The engine still consumes only `lesson.text`; no exercise state is persisted.
- Backend bindings are imported lazily; all binding calls must degrade gracefully in browser mode (no backend → first-run behavior, no errors).
- Schema migrations branch from the stored `schema_version` in `db.go`; bump to 3.
- Bindings are regenerated with `wails3 task common:generate:bindings` (note the `common:` namespace — plain `wails3 task generate:bindings` does not exist).
- Do not stage files or create git commits.
- No README update: no workflow changes. `ARCHITECTURE.md` does get a small update (Step 4).

## Plan

- [x] Step 1 — (red) Extend `store_test.go` (package `main`): (a) update the fresh-database and v1-migration tests to expect `schema_version = "3"`; (b) add a test that a database pre-seeded at version 2 (meta table, `schema_version = '2'`, `results` table) migrates to 3 and gains a `settings` table; (c) `Settings()` returns an empty (non-nil) map on a fresh database; (d) `SetSetting` persists a key/value and `Settings()` returns it; (e) `SetSetting` on an existing key overwrites the value (upsert, no duplicate row). Confirm the new tests fail. (green) In `db.go`, extend `migrate`: when the stored version is below 3, create the `settings` table and bump the version to 3:

  ```sql
  CREATE TABLE IF NOT EXISTS settings (
      key TEXT PRIMARY KEY,
      value TEXT NOT NULL
  )
  ```

  In a new `settings.go`, implement on `*Store`: `Settings() (map[string]string, error)` (SELECT all rows into a map; return an empty map when the table is empty) and `SetSetting(key, value string) error` using an upsert (`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`). Verifiable outcome: `go test ./...` passes.

- [x] Step 2 — Expose settings to the frontend: add `GetSettings() (map[string]string, error)` and `SetSetting(key, value string) error` as thin wrappers on `AppService` in `appservice.go`, then regenerate bindings with `wails3 task common:generate:bindings` from the repo root. Verifiable outcome: `frontend/bindings/` contains the new methods; `cd frontend && deno task build` succeeds.

- [x] Step 3 — Restore and persist UI state in `frontend/src/App.svelte`. On mount (inside the existing lazy-binding try/catch so browser mode degrades to the first-run behavior): call `GetSettings()`; determine the initial `page` — missing key → `"lessons"` (first run), value in the page union → that value, anything else → `"tutor"`; determine `selectedLessonId` — missing key → `DEFAULT_LESSON.id`, value present in `LESSONS` → that id, anything else → `DEFAULT_LESSON.id`. Apply both, then set `restored = true`. Add a `$effect` that, when `restored` is true, persists both keys with `SetSetting("page", page)` and `SetSetting("lesson_id", selectedLessonId)` (fire-and-forget with errors swallowed, matching the app's other binding calls). Verifiable outcome: `deno task build` succeeds; in the running app the startup page and selected lesson follow the rules above.

- [x] Step 4 — Update `ARCHITECTURE.md`: the SQLite section mentions the `settings` table (schema version 3) holding UI state (last page and selected lesson) so the app reopens where the user left off. No README update: no workflow changed.

- [x] Step 5 — Full validation (see Validation) and the manual smoke test.

## Validation

```sh
# from $PRO_PATH/machina
cd frontend && deno task test
```

Expected: all tests pass (51 existing + any new).

```sh
# from $PRO_PATH/machina
go test ./...
```

Expected: the extended `store_test.go` tests pass.

```sh
# from $PRO_PATH/machina
cd frontend && deno task build
```

Expected: Vite production build completes without errors.

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Manual checks:

- With a fresh database (delete `machina.db` next to the binary first): the app starts on the lessons list (first run).
- Select a lesson other than the first, quit the app, relaunch: the tutor page opens with that lesson selected, exercise in the ready state ("Type to start").
- Open the lessons list, quit, relaunch: the lessons list opens.
- Open the Stats page, quit, relaunch: the Stats page opens.
- In browser mode (`cd frontend && deno task dev`, open the Vite URL in a plain browser): the app opens on the lessons list with no errors.

## Deviations & notes

- Browser-mode fallback: the plan's existing catch-block comment said "stay on the tutor page", but scope decision 3 requires browser mode to show the lessons list (first-run behavior). The catch block in `App.svelte` now sets `page = "lessons"` and `restored = true` (persistence stays a no-op there because `backend` remains null).
- The two existing schema tests were renamed to reflect version 3 (`TestFreshDatabaseIsAtVersion3WithResultsAndSettingsTables`, `TestV1DatabaseMigratesToVersion3WithResultsAndSettingsTables`), matching the updated expectations.
- The restore logic lives in two small helpers (`restorePage`, `restoreLessonId`) in `App.svelte` so the fallback rules are typed without casts; behavior matches the plan exactly.
- Automated validation passed: `go test ./...`, `deno task test` (51 passed), `deno task build`. The manual smoke test (`wails3 task dev` relaunch scenarios) was not run in this session and is left to the user.
- Design intent (user, 2026-11-30): the lessons list is a first-class destination, not a picker — like Stats, and like future pages (lesson info, techniques, etc.). Remembering the page the user was on at quit, whatever it is, is the intended long-term behavior. When adding a new page: extend the `page` union in `App.svelte`, add it to `restorePage`'s valid values, and the native Navigate menu — the generic `settings` table needs no change.
- The Zed Svelte language server reports stale "Property 'SetSetting'/'GetSettings' does not exist" errors on `App.svelte` after the bindings regeneration; the file on disk contains both methods and `deno task build` compiles cleanly, so this is an LS cache artifact that clears on a window reload.
- Follow-up fix (post-implementation bug report): concurrent `SetSetting` calls (the effect fires the `page` and `lesson_id` writes together) raced on separate SQLite connections and the loser failed with `SQLITE_BUSY`, silently dropping the write — the stored `page` could stay `"lessons"`, so every relaunch reopened the lessons list. Fixed in `db.go` by adding `?_pragma=busy_timeout(5000)` to the DSN so concurrent writers queue instead of failing; regression test `TestConcurrentSetSettingWritesAllSucceed` added to `store_test.go`.
