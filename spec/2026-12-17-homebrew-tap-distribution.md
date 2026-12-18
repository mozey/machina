# Homebrew tap distribution + download docs (free code-signing story)

Status: draft
Created: 2026-12-17

## Context

The macOS `.app` is ad-hoc signed (`build/darwin/Taskfile.yml` `codesign:adhoc`), so Gatekeeper cannot verify its publisher. A browser-downloaded copy is quarantined and macOS blocks it ("cannot verify the developer", or "damaged and can't be opened" on Sequoia+). Today the only workaround is manual: `xattr -dr com.apple.quarantine` or System Settings → Privacy & Security → "Open Anyway" (right-click → Open no longer works for unsigned apps on Sequoia+). This is documented at the bottom of `README.md`.

Notarization — the only thing that removes the warning entirely for browser downloads — requires a paid Apple Developer Program membership. This plan implements the three free options the maintainer chose:

- **B — Homebrew tap** (`brew install --cask mozey/tap/machina`): Homebrew downloads release assets with `curl`, which does **not** set the `com.apple.quarantine` xattr. No quarantine → Gatekeeper never engages → the ad-hoc signature is fine and the app opens with no warning. This is the only free path where the app genuinely "just runs".
- **A — better docs**: keep the README workaround section but restructure it around the new install paths and current macOS behavior.
- **C — curl download instructions**: same no-quarantine mechanism as B, for users without Homebrew.

### Key decisions and rejected alternatives

- **The tap must be a separate GitHub repo named `mozey/homebrew-tap`.** A Homebrew tap is a git repo whose root contains `Casks/`/`Formula/`; the short install form `mozey/tap/...` requires the repo name `homebrew-tap`. Tapping an arbitrary repo URL (e.g. the machina repo itself) is possible but would force `Casks/` to live at the machina repo root and make every user clone the whole app repo — rejected. The **cask source of truth stays in this repo**: mage generates `Casks/machina.rb` and syncs it to the tap repo, so the tap is a thin published artifact, never hand-edited.
- **`taprelease` must not publish the draft release.** The existing flow deliberately creates drafts for manual review (`Magefile.go` `Release()`). Instead, `TapRelease()` verifies the release asset URL is publicly reachable (`curl -fIL`) and fails with a clear message when the release is still a draft — the guard doubles as the "you forgot to publish" check.
- **Self-signed certificates and free Apple ID "personal team" signing are rejected**: neither produces a Developer ID certificate, so Gatekeeper treats them identically to ad-hoc for other users. No distribution benefit.
- **Known limitation — now planned as a prerequisite:** `OpenStore()` in `db.go` creates `machina.db` next to the executable — inside `machina.app/Contents/MacOS/` when run as a bundle. A brew install puts the bundle under Homebrew's Caskroom: writes land inside the (user-writable) bundle, break the ad-hoc signature (harmless when not quarantined), and are wiped on every `brew upgrade`. This is planned in `spec/2026-12-17-db-user-config-dir.md`, which **must be implemented before this plan** — do not start this plan until that one is done.
- **Artifact naming** comes from the existing helpers in `Magefile.go` (`darwinArtifactName` etc.); the cask URL points at `machina-<version>-darwin-universal.zip`, which `ditto` produces with `machina.app` as the top-level entry — exactly what a cask `app` stanza expects.

## Constraints

- No new Go dependencies: sha256 via `crypto/sha256`, everything else stdlib.
- Follow the existing `Magefile.go` patterns exactly: all external commands go through the `runCommand` hook so `Magefile_test.go`'s `fakeRunner` can record them; pure helpers are separately testable.
- The tap repo location is `TAP_DIR` from the environment, defaulting to `../homebrew-tap` relative to the repo root (a sibling project). Never hardcode machine-specific absolute paths in versioned files — use `$TAP_DIR` / `$PRO_PATH` in docs (project rule).
- Build artifacts stay under `bin/` (project rule). The generated release-notes file goes to `bin/release-notes-<version>.md` (`bin/` is gitignored), which keeps `TestReleaseCommands` exact-match assertions possible.
- Do not change the draft-release review flow; do not auto-publish.
- Cask token and filename must be `machina` (`Casks/machina.rb`); the tap user/repo is `mozey/tap`.
- Per project rules: `README.md`'s "Workflows that differ from standard Wails" list must be updated in the same change when a workflow is added.
- Git commits happen only inside the tap repo (via `git -C "$TAP_DIR"`), never in the machina repo.

## Plan

- [ ] Step 1 — Red: extend `Magefile_test.go` with failing tests for the new helpers and targets. Add: `TestCaskContent` (asserts `caskContent("0.1.0", "<sha>")` returns the exact cask text below, with the version/sha interpolated); `TestReleaseNotes` (asserts `releaseNotes("0.1.0")` contains the brew install line `brew install --cask mozey/tap/machina`, the curl download URL `https://github.com/mozey/machina/releases/download/v0.1.0/machina-0.1.0-darwin-universal.zip`, the `xattr -dr com.apple.quarantine machina.app` fallback, and the "Open Anyway" mention); `TestFileSHA256` (write a temp file with known bytes, assert the known hex digest); `TestTapDir` (default `../homebrew-tap`, overridden by `TAP_DIR` via `t.Setenv`); `TestTapCaskCommands`, `TestTapReleaseCommands`, `TestTapInitCommands` (fakeRunner call sequences as in the existing tests); and update `TestReleaseCommands` to expect the `gh release create` call to include `--notes-file bin/release-notes-0.1.0.md` before the artifact paths. Run `go test -tags mage .` and confirm it fails (compile error counts as red).

- [ ] Step 2 — Green (helpers + `TapCask`): implement in `Magefile.go`: `tapDir()` (env `TAP_DIR`, default `../homebrew-tap`, error when the dir does not exist, message telling the user to run `mage tapinit`); `fileSHA256(path)`; `caskContent(version, sha256)` producing exactly:

  ```ruby
  cask "machina" do
    version "0.1.0"
    sha256 "<sha>"

    url "https://github.com/mozey/machina/releases/download/v#{version}/machina-#{version}-darwin-universal.zip"
    name "machina"
    desc "Cross-platform typing tutor inspired by stamina"
    homepage "https://github.com/mozey/machina"

    livecheck do
      url "https://github.com/mozey/machina/releases/latest"
      regex(/machina[._-]v?(\d+(?:\.\d+)+)[._-]darwin(?:-universal)?\.zip/i)
    end

    app "machina.app"
  end
  ```

  (with the literal version interpolated into `version "..."`; `#{version}` stays as Ruby interpolation in the url line). No `zap` stanza: the app keeps user data (the db) locally and there is nothing to clean beyond the bundle. Then `TapCask()`: read version, require `bin/<darwinArtifactName>` to exist (clear error: run `mage builddarwin` first), compute its sha256, ensure `<tapDir>/Casks/` exists, write `Casks/machina.rb`, print the written path. Run `go test -tags mage .` — the Step 2 tests pass.

- [ ] Step 3 — Green (`TapRelease` + `TapInit`): `TapRelease()`: read version; require the darwin zip under `bin/` (same error as TapCask); verify the asset is publicly downloadable with `curl -fIL https://github.com/mozey/machina/releases/download/v<version>/<darwinArtifactName>` (a draft release fails here — surface a message: "release asset not publicly reachable; publish the draft release first (gh release publish v<version>)"); compute sha256; write the cask as in TapCask; then inside the tap repo via `git -C <tapDir>`: `add Casks/machina.rb`, skip commit+push when `diff --cached --quiet` succeeds (nothing changed), otherwise `commit -m "machina <version>"` and `push`. `TapInit()`: one-time setup — check the repo exists with `gh repo view mozey/homebrew-tap`, create it with `gh repo create mozey/homebrew-tap --public` when absent; clone into `tapDir()` with `git clone https://github.com/mozey/homebrew-tap <tapDir>` when the local dir is missing; write a short `<tapDir>/README.md` ("Homebrew tap for mozey's projects. Install machina with: brew install --cask mozey/tap/machina") only when missing; then call the same logic as `TapRelease()`. Run `go test -tags mage .` — all tests pass.

- [ ] Step 4 — Green (`Release` notes): implement `releaseNotes(version)` returning the markdown body below (version interpolated), and change `Release()` to write it to `bin/release-notes-<version>.md` and pass `--notes-file bin/release-notes-<version>.md` to `gh release create` (keep `--draft --generate-notes`; gh prepends the notes body to the generated notes). Body:

  ````markdown
  ## Install (macOS)

  **Homebrew — no Gatekeeper warning:**

  ```sh
  brew install --cask mozey/tap/machina
  ```

  **Direct download with curl — no Gatekeeper warning** (curl does not set the quarantine attribute):

  ```sh
  curl -fLO https://github.com/mozey/machina/releases/download/v<version>/machina-<version>-darwin-universal.zip
  unzip machina-<version>-darwin-universal.zip
  open machina.app
  ```

  **Browser download — macOS Gatekeeper will warn** ("cannot verify the developer"; "damaged and can't be opened" on Sequoia+). After unzipping, either run `xattr -dr com.apple.quarantine machina.app`, or open System Settings → Privacy & Security → "Open Anyway" (right-click → Open does not work for unsigned apps on macOS Sequoia and later).

  Windows and Linux artifacts are attached to this release; see the README for Linux runtime requirements.
  ````

  Run `go test -tags mage .` — all tests pass.

- [ ] Step 5 — README: rewrite the "### macOS: opening a downloaded build" section in `README.md` to lead with `brew install --cask mozey/tap/machina`, then the curl route (no quarantine), then the browser-download fallback (`xattr -dr` / "Open Anyway", Sequoia note). Update the Release section: document `mage tapinit` (one-time), the order `mage release` → review → `gh release publish v<version>` → `mage taprelease`, and the `TAP_DIR` env var (default `../homebrew-tap`). Add a row to the "Workflows that differ from standard Wails" table: publishing to Homebrew has no standard-Wails equivalent — `mage taprelease` syncs the generated cask to the `mozey/homebrew-tap` repo.

- [ ] Step 6 — Live validation against the real tap (requires `gh` auth and Homebrew; see Validation). If no published release exists for the current `VERSION`, cut one first: `mage release`, review the draft (check the notes body renders), `gh release publish v<version>`.

## Validation

```sh
# from $PRO_PATH/machina

# unit tests (must pass after the green steps)
go test -tags mage .

# generate the cask locally and inspect it (needs bin/machina-<version>-darwin-universal.zip)
mage builddarwin
mage tapcask
cat "$TAP_DIR/Casks/machina.rb"   # TAP_DIR unset → ../homebrew-tap

# style-check the generated cask (requires Homebrew)
brew style "$TAP_DIR/Casks/machina.rb"

# one-time tap setup: creates mozey/homebrew-tap on GitHub, clones it, pushes the cask
mage tapinit

# after publishing the release for the current VERSION (draft assets are not publicly
# reachable, so taprelease fails by design until then):
gh release publish v$(cat VERSION)
mage taprelease

# end-to-end from a fresh machine view
brew tap mozey/tap
brew audit --cask mozey/tap/machina
brew install --cask mozey/tap/machina
open -a machina   # window opens on the typing tutor, no Gatekeeper warning, no System Settings visit
brew uninstall --cask machina
```

Manual checks:

- `brew install --cask` opens the app with **no** Gatekeeper warning and no System Settings visit — this is the acceptance criterion for option B.
- A browser-downloaded zip still triggers the warning (expected); the README instructions resolve it.
- `brew audit --cask mozey/tap/machina` passes with the livecheck stanza resolving.
- The draft release body shows the Install section above the auto-generated notes.
- Re-running `mage taprelease` with an unchanged version is a no-op (no empty commit, no push).

## Deviations & notes

(The implementing agent appends here: what changed relative to the plan and why. Empty at planning time.)
