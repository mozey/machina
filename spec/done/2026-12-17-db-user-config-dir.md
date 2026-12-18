# Store machina.db in the user config directory

Status: done
Created: 2026-12-17

**Prerequisite: implement this plan BEFORE `spec/2026-12-17-homebrew-tap-distribution.md`.** The Homebrew cask installs `machina.app` under Homebrew's Caskroom; with the current next-to-executable db location, every `brew upgrade` would wipe the user's practice history and each write would break the bundle's ad-hoc signature. The tap plan must not go live until this lands.

## Context

`OpenStore()` in `db.go` resolves the database as `machina.db` next to the executable (`filepath.Dir(os.Executable())`). That works for `./bin/machina` from a checkout, but when the app runs as a packaged bundle the db is created inside `machina.app/Contents/MacOS/` — hidden from the user, wiped when the bundle is replaced, and (once installed to `/Applications` or a Caskroom) inside a location the app should not mutate.

The fix: store the db in the OS user config directory, in a per-app subdirectory — `os.UserConfigDir()` + `machina/machina.db`:

- macOS: `~/Library/Application Support/machina/machina.db`
- Windows: `%AppData%\machina\machina.db`
- Linux: `$XDG_CONFIG_HOME/machina/machina.db` (default `~/.config/machina/`)

### Key decisions and rejected alternatives

- **Env override `MACHINA_DB` is non-negotiable.** `mage demovideo` stages a throwaway binary under `bin/demo/`, warm-launches it so it creates a db, then seeds that db with `sqlite3` and relaunches (`demoSteps` in `demovideo.go`; `StagedDB` is `bin/demo/machina.db`). With the db in UserConfigDir, a staged launch would create and seed the **maintainer's real db** in `~/Library/Application Support/machina/` — destroying real practice history. The demo launch steps must set `MACHINA_DB=bin/demo/machina.db`. The override also keeps tests hermetic.
- **One-time non-destructive migration of the legacy db.** Existing checkouts have `machina.db` next to the binary with real history. On first run with the new logic: when `MACHINA_DB` is unset, the new-location db does not exist, and a legacy db exists next to the executable, copy it (plus `-wal`/`-shm` sidecars when present) to the new location. Copy, not move — the original stays untouched as a backup. Rejected: ignoring the legacy db (silently loses the maintainer's ~history and custom lessons); symlinking (fragile across platforms, breaks bundle signatures).
- **Keep `openStore(dbPath)` unchanged.** All existing store tests call it with explicit paths; only `OpenStore()` gains the resolution + migration logic.
- **No schema change.** This is a storage-location change only; `schema_version` stays 4 and `migrate()` is untouched.

## Constraints

- No new dependencies; stdlib only (`os`, `path/filepath`).
- Env var name is exactly `MACHINA_DB`; when set, its value is used verbatim as the db file path and **all** migration logic is skipped (the demo and tests must never touch the real config dir).
- `MkdirAll` the parent directory of the resolved db path before opening (UserConfigDir/machina may not exist; UserConfigDir itself may not exist either).
- Do not change `openStore(dbPath)`'s signature or behavior; do not touch `migrate()`.
- The demo pipeline (`demovideo.go`) keeps `StagedDB = bin/demo/machina.db` — only how the staged app is told about it changes.
- Docs rule: no machine-specific absolute paths in versioned files; use `$HOME`-style references.
- Git commits happen only where the task requires none in this repo — this plan makes no commits.

## Plan

- [x] Step 1 — Red: add failing tests to `store_test.go` (package `main`, no build tag): `TestDBPathEnvOverride` (`t.Setenv("MACHINA_DB", filepath.Join(t.TempDir(), "x.db"))`; `dbPath()` returns exactly that value); `TestDBPathDefault` (unset `MACHINA_DB`, point the OS config dir at a temp dir — on darwin via `t.Setenv("HOME", ...)`, on Linux via `t.Setenv("XDG_CONFIG_HOME", ...)`, skip on windows — assert the returned path ends with `machina/machina.db` and that the `machina` parent directory now exists, i.e. `dbPath()` created it); `TestOpenStoreMigratesLegacyDB` (build a legacy db by calling `openStore` at `<tmpdir>/legacy/machina.db`, insert one `results` row and one `settings` row through the store, close it; copy the legacy binary next to a fake "executable" is unnecessary — instead `t.Setenv("MACHINA_DB", "")` is wrong, so unset the var via `os.Unsetenv` in a helper, place the legacy db in a temp dir and pass that dir as the "executable dir" by refactoring `OpenStore()` to accept the exe dir as a parameter — see Step 2; assert the new-location db exists, contains the seeded row, and is at schema_version 4; assert the legacy file still exists). Also extend `demovideo_test.go`: the `warm-launch` and `launch` steps must carry `MACHINA_DB=<cfg.StagedDB>` in their environment (assert via the new `env` field added in Step 3). Run `go test .` and confirm red.

- [x] Step 2 — Green (db location + migration) in `db.go`: add `dbPath() string, error`-style resolution — exact shape: `func dbPath(exeDir string) (string, error)` returning `os.Getenv("MACHINA_DB")` when set (no mkdir, no migration); otherwise `dir := filepath.Join(os.UserConfigDir(), "machina")`, `os.MkdirAll(dir, 0o755)`, return `filepath.Join(dir, "machina.db")`. Change `OpenStore()` to `OpenStoreExe(exeDir string)`-style injection OR keep `OpenStore()` and add an unexported `openStoreLegacy(exeDir string)` — preferred minimal shape: `OpenStore()` keeps zero args for `main.go`, resolves `exeDir` via `os.Executable()`, then calls `openStoreAt(exeDir)` which: resolves `dbPath(exeDir)`; when `MACHINA_DB` is unset and the resolved db does not exist and `filepath.Join(exeDir, "machina.db")` does, copies the legacy db and any `-wal`/`-shm` siblings to the new location before opening. Keep `openStore(dbPath)` untouched and have `openStoreAt` call it. `main.go` needs no change. Run `go test .` — the Step 1 db tests pass.

- [x] Step 3 — Green (demo pipeline) in `demovideo.go`: add an `env []string` field to `demoStep`; in `DemoVideo`'s executor, apply `cmd.Env = s.env` when non-nil (base env plus the override — build with `append(os.Environ(), "MACHINA_DB="+cfg.StagedDB)`); set that env on the `warm-launch` and `launch` steps. `StagedDB` stays `bin/demo/machina.db` and the `seed` step still pipes into it. Run `go test .` — all tests pass, including the updated `demovideo_test.go` assertions.

- [x] Step 4 — Docs: `README.md` Quick Start — replace "machina.db is created next to the binary" and the `sqlite3 bin/machina.db 'select ...'` verification with the new location (`$HOME/Library/Application Support/machina/machina.db` on macOS; name the per-OS base dirs once). `ARCHITECTURE.md` SQLite section — replace "created next to the executable on first run" with the UserConfigDir location, and note the `MACHINA_DB` override and the one-time legacy copy. Leave the `.gitignore` `machina.db` entries as-is (they still cover repo-local override paths).

- [x] Step 5 — Manual verification of the migration path on this machine (see Validation), then the tap plan (`spec/2026-12-17-homebrew-tap-distribution.md`) can be implemented.

## Validation

```sh
# from $PRO_PATH/machina

# unit tests (red first, then green)
go test .

# mage tests still pass (Magefile untouched, but run the full suite)
go test -tags mage .
```

Manual checks:

- `wails3 build && ./bin/machina` — after first run, `machina.db` exists at the UserConfigDir location (`$HOME/Library/Application Support/machina/machina.db` on macOS) and **not** next to the binary; the About dialog shows schema version 4.
- With a pre-existing `bin/machina.db` containing history: first run copies it — the Stats page still shows the old graph, and the original `bin/machina.db` is still present (copy, not move).
- Second run does not re-copy (delete a row via `sqlite3`, restart, confirm the deletion persists — no overwrite from the legacy file).
- `mage demovideo` — the recording still shows the seeded ~6-week history, and the real db's mtime is unchanged afterwards (`ls -la "$HOME/Library/Application Support/machina/"`).
- `MACHINA_DB=/tmp/test.db ./bin/machina` creates and uses exactly that file.

## Deviations & notes

- **Sidecar test restructured.** Asserting dummy `-wal`/`-shm` content through `openStoreAt` is impossible: once the store opens the migrated db, SQLite rebuilds its own live `-shm` (and resets `-wal`), overwriting the copied bytes. The end-to-end `TestOpenStoreMigratesLegacyDB` keeps the plan's assertions (new db exists, seeded rows survived, schema_version 4, legacy file intact); sidecar copying plus the run-at-most-once guarantee are covered by a new `TestMigrateLegacyDBCopiesSidecars` that calls `migrateLegacyDB` directly.
- **Added `TestOpenStoreEnvOverrideSkipsMigration`.** Beyond the plan's test list: with `MACHINA_DB` set, `openStoreAt` must not copy the legacy db into the override path. Cheap and directly encodes the "all migration logic is skipped" constraint.
- **`dbPath(exeDir)` keeps the plan's exact shape** even though `exeDir` is unused today (the env override returns verbatim, the default path derives from `os.UserConfigDir()`); the parameter keeps the signature stable if resolution ever needs the exe dir.
- **Manual verification on this machine (2026-12-18):** `wails3 build` + first run created `$HOME/Library/Application Support/machina/machina.db` (40960 bytes) and nothing next to the binary; the legacy `bin/machina.db` kept its mtime and 1 results + 4 settings rows (copy, not move); the migrated db reads schema_version 4 with the legacy rows present; deleting the results row and restarting persisted the deletion (no re-copy); `MACHINA_DB=/tmp/test.db ./bin/machina` created and used exactly that file. **Not run:** the full `mage demovideo` recording (multi-minute screen capture driving keyboard/mouse with macOS permission grants) — the env change it depends on is covered by `TestDemoSteps` asserting `MACHINA_DB=<cfg.StagedDB>` on the `warm-launch` and `launch` steps; run `mage demovideo` once before relying on a regenerated GIF, and confirm the real db's mtime is unchanged afterwards.
- No commits made, per the plan.
