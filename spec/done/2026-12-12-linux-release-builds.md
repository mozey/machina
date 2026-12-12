# Linux release builds

Status: done
Created: 2026-12-12

## Context

`mage buildall` / `mage release` (see `spec/done/2026-12-09-mage-build-release.md`) currently produce only `bin/machina-<version>-darwin-universal.zip` and `bin/machina-<version>-windows-amd64.exe`. The 2026-12-09 plan deliberately deferred Linux; this plan adds it.

Everything needed already exists in `build/linux/Taskfile.yml`: its `build` task auto-dispatches to `build:docker` when run from a non-Linux host (Linux requires CGO for the GTK/WebKit webview, so cross-compilation from macOS goes through Docker). The `wails3` CLI auto-namespaces platform Taskfiles, so the wrap target is `wails3 task linux:build` — same pattern as the existing `darwin:package:universal` and `windows:build` wraps in `Magefile.go`.

User decisions (2026-12-12):

- **Artifact: raw binary** `machina-<version>-linux-amd64` — mirrors the Windows `.exe` approach; no AppImage/deb/rpm packaging (rejected for now: AppImage generation from a macOS host pulls in linuxdeploy/appimagetool and is the flakiest path; deb/rpm target specific distros — can be added later via the Taskfile's existing `create:*` targets).
- **Architecture: amd64 only** — matches the Windows artifact naming; the Docker path also supports arm64 if needed later.

Environment facts verified at planning time: Docker is installed and running on the dev machine, but the `wails-cross` cross-compilation image is **missing** and must be built once (`wails3 task setup:docker`, ~800MB download — see Step 1).

How the Docker path works (so the implementer doesn't have to re-derive it): `wails3 task linux:build` on macOS runs `build:docker`, which builds the frontend on the host (Deno, via `common:build:frontend`), then runs the `wails-cross` container with the repo mounted at `/app` (`wails3 tool docker-mounts` handles the Go module cache mounts). Inside the container, `build/docker/Dockerfile.cross`'s `build.sh` compiles with `CGO_ENABLED=1 CC=gcc GOOS=linux GOARCH=amd64 -tags production -trimpath -ldflags="-s -w"` and writes `bin/machina-linux-amd64`; the Taskfile then moves it to the default output `bin/machina`. So after `wails3 task linux:build`, the binary is at `bin/machina` and must be copied to its versioned name immediately (same pattern as `BuildWindows`).

Output-collision analysis for `BuildAll`: the Linux build overwrites `bin/machina`, which the darwin build also produces — but the darwin artifact is zipped by `BuildDarwin` before `BuildLinux` runs, and Windows writes `bin/machina.exe` (unaffected). Order darwin → windows → linux is therefore safe; each artifact is copied to its versioned name immediately after its own build.

Design decisions and rejected alternatives:

- **Wrap `wails3 task linux:build`** (chosen) vs reimplementing the Docker build in Mage — rejected: duplication and drift from the Taskfile contract, same reasoning as the 2026-12-09 plan.
- **Pass `ARCH=amd64` explicitly** (chosen) vs relying on the Taskfile default — the `build:docker` `DOCKER_ARCH` var already defaults to `amd64`, but the explicit var makes the artifact name truthful and symmetric with `BuildWindows` (which must pass it because its default is the host arch).
- **Copy `bin/machina` → versioned name** (chosen) vs changing the Taskfile `OUTPUT` — rejected changing `build/`: the Taskfiles are the wrapped contract and must not be modified.
- **No packaging formats** (user decision) vs AppImage/deb/rpm — deferred; the Taskfile's `create:appimage` / `create:deb` / `create:rpm` targets remain available for a follow-up plan.

## Constraints

- Do not modify anything under `build/` — the Taskfiles are the wrapped contract; wrap the existing target name exactly (`linux:build`).
- `Magefile.go` and `Magefile_test.go` stay `package main` with the `//go:build mage` tag; no identifier collisions with `main.go`/`appservice.go`/`db.go`/`results.go`/`settings.go`; no `func main` in the magefile. Doc comments must stay backtick-free (mage embeds them in backtick string literals — backticks break `mage -l`).
- Tests run with `go test -tags mage ./...`; the red/green contract uses the existing injectable `runCommand` var (declared in `Magefile.go` with the exec default).
- Binaries stay under `bin/` (project rule: no build artifacts outside `bin/`).
- Do not stage or commit anything (user handles git).
- README.md's "Workflows that differ from standard Wails (Node/npm)" list and the Release section must be updated in the same change (project rule).
- Markdown files: unwrapped paragraphs (single long lines), per global authoring rules.
- The Docker image build (Step 1) needs network access and ~800MB of downloads; it is a one-time setup, not part of `BuildLinux`.

## Plan

- [x] Step 1 — One-time environment setup: build the cross-compilation image with `wails3 task setup:docker` (runs `docker build -t wails-cross -f build/docker/Dockerfile.cross build/docker/`; ~800MB, needs network). Verify: `docker image inspect wails-cross` exits 0. If this step was already done in a previous session, skip it.
- [x] Step 2 — RED: extend `Magefile_test.go` with failing tests that define the Linux contract before any Magefile change. Required tests: (a) extend `TestArtifactNames` — a `linuxArtifactName("0.1.0")` helper returns `machina-0.1.0-linux-amd64` (this fails to compile until the helper exists — that is the red state); (b) `TestBuildLinuxCommands` — running the Linux build logic records, in order: `wails3 task linux:build ARCH=amd64`, then a copy of `bin/machina` to `bin/machina-0.1.0-linux-amd64`; (c) extend the build-all coverage — the all-platforms logic records darwin, then windows, then linux, in that order; (d) extend `TestReleaseCommands` — `gh release create` is invoked with all three artifact paths (`darwin-universal.zip`, `windows-amd64.exe`, `linux-amd64`) after the tag/push/build steps. Run `go test -tags mage ./...` and confirm it fails to compile / fails (red).
- [x] Step 3 — GREEN: implement in `Magefile.go`: a `linuxArtifactName(version string) string` helper returning `machina-<version>-linux-amd64`; a `BuildLinux()` target that reads the version, runs `wails3 task linux:build ARCH=amd64`, then copies `bin/machina` to `bin/<linuxArtifactName>`; extend `BuildAll()` to run darwin → windows → linux; extend `Release()` to attach the Linux artifact as the third path in `gh release create`. Keep doc comments backtick-free. Run `go test -tags mage ./...` and confirm green.
- [x] Step 4 — Verify targets and the app build are unaffected: `mage -l` lists `buildlinux` alongside the existing targets; `go build ./...` still succeeds (Magefile excluded by the build tag); `go vet ./...` is clean.
- [x] Step 5 — Real build verification: run `mage buildlinux` (first run pulls the frontend build through Deno on the host, then cross-compiles in Docker; expect several minutes) and confirm `bin/machina-0.1.0-linux-amd64` exists and `file` reports an ELF 64-bit x86-64 executable. Then run `mage buildall` and confirm all three versioned artifacts exist in `bin/` and that `bin/machina.app` / `bin/machina.exe` are still produced correctly (no collision regressions).
- [x] Step 6 — Update `README.md`: in the "Workflows that differ from standard Wails (Node/npm)" table, extend the Mage row to mention `mage buildlinux`; in the Release section, add the Linux artifact to the artifact list (`bin/machina-<version>-linux-amd64` — raw ELF binary, requires GTK/WebKit runtime libs on the target distro), replace the "There is no Linux artifact for now" sentence with a note that Linux cross-compiles via Docker and requires the one-time `wails3 task setup:docker` image build (~800MB), and note `mage release` now attaches three artifacts.
- [x] Step 7 — Full validation pass: run every command in the Validation section below and confirm the expected outcomes. Do not run `mage release` for validation — `v0.1.0` already exists as a draft release; the three-artifact release path is covered by the Step 2/3 command tests and will be exercised at the next version bump.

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
mage buildlinux
file bin/machina-0.1.0-linux-amd64   # ELF 64-bit LSB executable, x86-64

mage buildall
ls -la bin/machina-0.1.0-darwin-universal.zip bin/machina-0.1.0-windows-amd64.exe bin/machina-0.1.0-linux-amd64
```

Manual checks: `bin/machina-0.1.0-linux-amd64` is a production build (`-tags production -trimpath -ldflags="-s -w"`, inherited from the Docker build script); the darwin zip still contains `machina.app/` as its top-level entry and the Windows `.exe` is still a PE executable after a full `mage buildall` (no output-collision regression). At the next version bump, `mage release` should create a draft release with exactly three artifacts.

## Deviations & notes

- **The stock `wails-cross` image cannot cross-compile to linux/amd64 on an arm64 host.** `setup:docker` builds the image for the host arch (arm64 on this machine); inside that container `build.sh` compiles Linux targets with the container's *native* gcc, and aarch64 gcc rejects `-m64` (`gcc: error: unrecognized command-line option '-m64'`). The plan's assumption that the setup:docker image suffices was wrong. Fix (user approved 2026-12-12): `BuildLinux` passes `CROSS_IMAGE=wails-cross-amd64` (a Taskfile CLI var override, verified to reach `build:docker`), and the amd64 image variant is built once with `docker build --platform linux/amd64 --load -t wails-cross-amd64 -f build/docker/Dockerfile.cross build/docker/` (~800MB download, ~3.9GB disk; the two arch variants share no layers). Test contract updated: the expected command is now `wails3 task linux:build ARCH=amd64 CROSS_IMAGE=wails-cross-amd64`.
- **The arm64 `wails-cross` image was removed** after the amd64 variant was built: macOS builds are native (no Docker) and Windows builds are CGO-free (no Docker), so the arm64 image served nothing in this repo's workflow. Restoring it later is one `wails3 task setup:docker` run. Net cost: one image on disk, one extra download.
- **Emulation dependency:** the amd64 container runs under Rosetta on Apple Silicon; the compile took ~1 min (frontend/bindings run on the host, only `go build` runs in the container). When Apple eventually removes Rosetta, Docker Desktop falls back to QEMU (slower but functional); the durable escape hatch is building the Linux artifact in GitHub Actions CI (real amd64 runners) — candidate follow-up plan.
- Pre-existing, unrelated: `go build ./...` fails on `machina/build/ios` (Wails template quirk — no `main` on darwin); the root package builds fine and `go vet ./...` is clean. Same as noted in the 2026-12-09 plan.
- `mage buildall` re-runs the full in-container `go build` each time (the Docker mounts include the module cache but not the build cache), so the Linux leg costs a few minutes per run under emulation.
