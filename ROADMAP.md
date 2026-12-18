# Roadmap

## Planned

- [ ] 2026-12-13 Hide non-essential keys on the on-screen keyboard (letters, digits, space, shifts, backspace, enter only) — spec/2026-12-13-hide-non-letter-keys.md

- [ ] 2026-12-18 Squircle app icon: re-plate the coin artwork on the Apple macOS icon grid (824×824 body, ≈185 corner radius) so the Dock icon matches other macOS apps; SVG source + Deno render script + regenerated .icns/.ico/Assets.car — spec/2026-12-18-squircle-app-icon.md

- [ ] 2026-12-13 Custom finger positioning: rename Mozey → Custom (default = mozey layout), reset-to-default, gear-button click-to-assign editor, dynamic "Scales — Custom positioning" lesson — spec/2026-12-13-custom-finger-positioning.md

## In progress

## Done

- [x] 2026-12-17 Homebrew tap distribution: `mozey/homebrew-tap` cask synced by `mage tapinit`/`tapcask`/`taprelease`, release install notes, README download docs (free code-signing story) — spec/done/2026-12-17-homebrew-tap-distribution.md

- [x] 2026-12-17 Store machina.db in the user config directory (`os.UserConfigDir()/machina`), `MACHINA_DB` override, one-time legacy copy, demo-pipeline env — **prerequisite for the tap plan** — spec/done/2026-12-17-db-user-config-dir.md

- [x] 2026-12-12 Wireframe hands flanking the keyboard, active finger outlined yellow — spec/done/2026-12-12-wireframe-hands.md

- [x] 2026-12-12 Demo video GIF at the top of the README, scripted recording via `mage demovideo` — spec/done/2026-12-12-demo-video-gif.md

- [x] 2026-12-12 Linux release builds: amd64 binary artifact via Docker cross-compilation, `mage buildlinux` + three-artifact release — spec/done/2026-12-12-linux-release-builds.md

- [x] 2026-12-12 Stats progress graph: WPM + accuracy over time, lesson filter, hover crosshair, Stats button on tutor page — spec/done/2026-12-12-stats-progress-graph.md

- [x] 2026-12-11 Finger position display: next-char finger label + zone highlight on the keyboard, regular/alternative toggle with info modal — spec/done/2026-12-11-finger-position-display.md

- [x] 2026-12-09 Custom lessons: create from txt file or manual entry, edit, delete — spec/done/2026-12-09-custom-lessons-from-txt.md

- [x] 2026-12-11 Resume in-progress exercise state across app restarts (typed chars incl. errors) — spec/done/2026-12-11-resume-exercise-state.md
- [x] 2026-12-09 Mage build & GitHub release tasks (macOS .app + Windows .exe artifacts, draft releases) — spec/done/2026-12-09-mage-build-release.md
