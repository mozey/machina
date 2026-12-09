# Mage build & GitHub release tasks

Status: done
Created: 2026-12-09

## Context

The repo builds with `wails3 task` (Task) via per-platform Taskfiles under `build/` (`build/darwin/Taskfile.yml`, `build/windows/Taskfile.yml`, `build/linux/Taskfile.yml`). Those Taskfiles already encode the hard parts — frontend build + bindings + icons, macOS universal (lipo) builds and `.app` bundling with ad-hoc codesign, Windows `.syso` generation and CGO-free cross-compilation, and Docker-based (`wails-cross` image) cross-compilation for Linux. There is no release workflow: no versioning, no artifact naming, no GitHub release step.

This feature adds a [Mage](https://magefile.org/) layer that **wraps** the existing `wails3 task` targets (decision: wrap, not reimplement — reimplementing would duplicate ~500 lines of platform logic and drift from the Wails template). Mage 1.15.0 is installed on the dev machine. It adds a `VERSION` file (starting at `0.1.0`), per-platform build targets, and a `release` target that creates a **draft** GitHub release with artifacts.

Release artifacts (user decision: macOS `.app` and Windows `.exe` only):

- `bin/machina-<version>-darwin-universal.zip` — the `.app` bundle zipped (GitHub releases cannot attach a directory; `ditto` preserves the bundle layout and macOS-specific resource forks).
- `bin/machina-<version>-windows-amd64.exe` — the raw Windows executable.

**Linux is deliberately dropped for now** (user decision, 2026-12-09): no Linux build target and no Linux artifact. It can be added later — `build/linux/Taskfile.yml` already supports Docker-based cross-compilation via the `wails-cross` image — but this plan must not add it.

Design decisions and rejected alternatives:

- **Wrap `wails3 task`** (chosen) vs reimplement builds in Go — rejected: duplication and drift risk.
- **`VERSION` file** (chosen) vs git-tag-driven versioning — rejected: user preference; also lets the version be read without git and embedded in artifact names consistently.
- **Draft release** (chosen) vs immediate publish — user decision; `gh release create --draft --generate-notes` creates the draft with auto-generated notes for manual review.
- **Zip the `.app` with `ditto -c -k --sequesterRsrc --keepParent`** vs `zip -r` — rejected `zip`: `ditto` is the macOS-standard way to bundle `.app` directories (handles resource forks, extended attributes, and keeps `machina.app` as the top-level entry in the archive).
- **Testable command dispatch via an injectable runner** (chosen) vs untestable shell-out helpers — the Magefile's targets call a package-level `runCommand` function variable; tests replace it with a fake that records invocations, so the red/green cycle can verify exactly which `wails3 task` / `ditto` / `gh` commands each target runs without executing them.
- **Drop Linux for now** (user decision) vs shipping a raw Linux binary — deferred: the Linux Taskfile needs Docker cross-compilation from macOS; revisit when Linux distribution matters.

Platform constraints the implementer must know:

- macOS builds (`darwin:package:universal`) require a macOS host (native CGO build + `lipo` + ad-hoc codesign). The dev machine is macOS.
- Windows builds cross-compile natively from macOS with `CGO_ENABLED=0` (pure-Go webview loader) — no Docker needed.
- Output collision: only the darwin build produces `bin/machina` (Windows produces `bin/machina.exe`), so `BuildAll` order (darwin → windows) has no overwrite risk; each platform's artifact is still copied to its versioned name immediately after its build.
- `gh` CLI is installed on the dev machine (user confirmed 2026-12-09); `gh auth login` must have been run at least once for `mage release` to work.

## Constraints

- Magefile must not break the app build: `Magefile.go` carries the `//go:build mage` build tag so `go build ./...` and the Wails build ignore it. The repo root is `package main` (`main.go`); `Magefile.go` and `Magefile_test.go` must also be `package main` and must not define `func main` or collide with identifiers in `main.go`/`appservice.go`/`db.go`/`results.go`/`settings.go`.
- Tests run with `go test -tags mage ./...` (the tag compiles `Magefile.go` + `Magefile_test.go` together; `main.go` also compiles under the tag, which is fine — `go test` generates its own entry point).
- Do not modify anything under `build/` — the Taskfiles are the wrapped contract; wrap their existing target names exactly (`darwin:package:universal`, `windows:build`). Do not add Linux targets (`linux:build`, `setup:docker`) — Linux is deliberately out of scope for this plan.
- Binaries stay under `bin/` (project rule: no build artifacts outside `bin/`).
- Do not stage or commit anything (user handles git); the `release` target creates the git tag itself via `git tag` — that is in-scope because the user asked for release creation.
- README.md's "Workflows that differ from standard Wails (Node/npm)" list must be updated in the same change (project rule).
- Markdown files: unwrapped paragraphs (single long lines), per global authoring rules.

## Plan

- [x] Step 1 — Create `VERSION` at the repo root containing exactly `0.1.0` (with trailing newline). Verify: `cat VERSION` prints `0.1.0`.
- [x] Step 2 — RED: create `Magefile_test.go` (`package main`, `//go:build mage` tag) with failing tests that define the contract before any Magefile exists. Tests use a fake runner injected into a package-level `runCommand` variable (declared in the test file is not possible — declare the hook in Step 3; to keep Step 2 compiling standalone, the tests may declare `var runCommand func(name string, args ...string) error` themselves and Step 3 must not redeclare it). Required tests: (a) `TestReadVersion` — `readVersion()` returns `0.1.0` from the repo `VERSION` file, trimmed; (b) `TestReadVersionMissing` — with `VERSION` absent (use `t.TempDir` + chdir or an injectable path), `readVersion()` returns an error; (c) `TestArtifactNames` — the artifact-name helpers produce `machina-0.1.0-darwin-universal.zip` and `machina-0.1.0-windows-amd64.exe` for version `0.1.0`; (d) `TestBuildDarwinCommands` — running the darwin build logic records, in order: `wails3 task darwin:package:universal`, then `ditto -c -k --sequesterRsrc --keepParent bin/machina.app bin/machina-0.1.0-darwin-universal.zip`; (e) `TestBuildWindowsCommands` — records `wails3 task windows:build`, then a copy of `bin/machina.exe` to `bin/machina-0.1.0-windows-amd64.exe`; (f) `TestReleaseCommands` — with the tag absent, records `git tag v0.1.0` then `gh release create v0.1.0 --draft --generate-notes --title machina v0.1.0` (title arg) followed by the two artifact paths; with the tag present (fake runner returns an error for the rev-parse check), no `git tag` is recorded. Run `go test -tags mage ./...` and confirm it fails to compile / fails (red).
- [x] Step 3 — GREEN: create `Magefile.go` (`package main`, `//go:build mage` tag, `// mage` build comment) implementing: `readVersion()` (reads `VERSION`, trims space, errors when missing/empty); the injectable `runCommand(name string, args ...string) error` (default impl runs the command via `exec.Command` and fails on non-zero exit, streaming combined output); artifact-name helpers; and Mage targets: `Version()` (prints the version), `BuildDarwin()` (runs `wails3 task darwin:package:universal` via `wails3 task`, then zips the `.app` with `ditto`), `BuildWindows()` (runs `wails3 task windows:build`, then copies `bin/machina.exe` → `bin/machina-<v>-windows-amd64.exe`), `BuildAll()` (darwin → windows, in that order), and `Release()` (reads version; checks tag existence with `git rev-parse -q --verify refs/tags/v<version>`; creates `git tag v<version>` when absent; runs the two builds via the same logic as `BuildAll`; then `gh release create v<version> --draft --generate-notes --title machina v<version> <two artifact paths>`; prints the release URL from `gh` output). All targets return `error`. Run `go test -tags mage ./...` and confirm green.
- [x] Step 4 — Verify the targets are discoverable and the app build is unaffected: `mage -l` lists `builddarwin`, `buildwindows`, `buildall`, `release`, `version`; `go build ./...` still succeeds (Magefile excluded by the build tag); `go vet ./...` is clean.
- [x] Step 5 — Real build verification: run `mage builddarwin` and confirm `bin/machina.app` and `bin/machina-0.1.0-darwin-universal.zip` exist (`unzip -l` shows `machina.app/` as the top-level entry); run `mage buildwindows` and confirm `bin/machina-0.1.0-windows-amd64.exe` exists (`file` reports a PE executable).
- [x] Step 6 — Update `README.md`: add a Mage row to the "Workflows that differ from standard Wails (Node/npm)" table (Mage wraps `wails3 task`; targets are lowercase, e.g. `mage builddarwin`), and add a short "Release" section documenting: `VERSION` file, `mage buildall`, the `mage release` prerequisite (`gh auth login`), and that `mage release` creates the git tag and a **draft** GitHub release with the two artifacts (macOS `.app` zip and Windows `.exe`).
- [x] Step 7 — Full validation pass: run every command in the Validation section below and confirm the expected outcomes, including `mage release` producing a draft release at `github.com/mozey/machina` with exactly the two artifacts attached.

## Validation

```sh
# Unit tests (red/green contract)
go test -tags mage ./...

# Targets discoverable
mage -l

# App build unaffected by the mage build tag
go build ./...
go vet ./...

# Real builds (from $PRO_PATH/machina)
mage builddarwin
ls -la bin/machina.app bin/machina-0.1.0-darwin-universal.zip
unzip -l bin/machina-0.1.0-darwin-universal.zip | head

mage buildwindows
file bin/machina-0.1.0-windows-amd64.exe

# Draft release (requires: gh auth login)
mage release
gh release view v0.1.0 --json isDraft,assets # isDraft=true, 2 assets
```

Manual checks: the draft release at `github.com/mozey/machina/releases` shows the two artifacts (`machina-0.1.0-darwin-universal.zip`, `machina-0.1.0-windows-amd64.exe`) with auto-generated notes, in draft state; unzipping the darwin artifact yields a launchable `machina.app` (ad-hoc signed); the Windows `.exe` is a production build (`-tags production -trimpath -ldflags="-w -s -H windowsgui"` — inherited from the wrapped Taskfile, spot-check with `file` output).

## Deviations & notes

- **`Release()` pushes the tag** (`git push origin v<version>`, after creating it if needed): `gh release create` refuses to run until the tag is on the remote ("tag v0.1.0 exists locally but has not been pushed"), which the plan missed. The push is idempotent, so re-running `mage release` is safe. This was validated against the real repo: the draft release was created with both artifacts.
- **`BuildWindows()` passes `ARCH=amd64`** to `wails3 task windows:build`: the Taskfile defaults `ARCH` to the host arch (arm64 on this machine), which produced an arm64 PE named `windows-amd64.exe`. The explicit arch makes the artifact name truthful. Test contract updated accordingly (`wails3 task windows:build ARCH=amd64`).
- **Backtick-free doc comments in `Magefile.go`**: mage embeds package/target doc comments inside backtick string literals in its generated file, so backticks in comments break `mage -l` with a syntax error. Use quotes instead.
- Pre-existing, unrelated: `go build ./...` fails on `machina/build/ios` (Wails template quirk — `main_ios.go` is `//go:build ios`, so that package has no `main` on darwin). The root package builds fine and `go vet ./...` is clean.
- The `runCommand` var ended up declared in `Magefile.go` (with the exec default) rather than the test file: mage compiles `Magefile_test.go` only under `go test`, so the var must live in the magefile for the targets to work.
