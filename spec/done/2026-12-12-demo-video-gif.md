# Demo video GIF at the top of the README

Status: done
Created: 2026-12-12

## Context

The README should open with a short video demonstrating the app. GitHub READMEs do not render video files committed to the repo (an `.mp4` blob shows as a plain download link), so the chosen format is an **animated GIF** (`docs/demo.gif`) embedded under the intro paragraph, with the full-quality recording kept out of the repo in `bin/` (gitignored). The whole recording pipeline is automated as a new Mage target so the user can regenerate the GIF for future releases with one command.

How the demo is produced: a fresh production build of the app is staged into a throwaway directory with a seeded throwaway database, launched, driven by **scripted keystrokes and native-menu clicks** (`osascript` System Events), screen-recorded with the macOS `screencapture` CLI, and encoded to GIF with `ffmpeg`. No app code (Go or frontend) changes.

Demo scenes (~13 s, matching the user's brief):

1. Tutor page with the default lesson (`home-fj`): type a few words while the on-screen keyboard highlights keys and finger zones.
2. Mid-typing, click the **Alternative** button on the method picker (`frontend/src/lib/keyboard/MethodPicker.svelte`) — the zone highlight and finger label visibly switch positioning styles; type a few more characters.
3. Navigate menu → Lessons (lesson catalog card, ~2 s), then Navigate menu → Stats (dual-axis WPM/accuracy graph + recent-runs table, ~3 s).

### Design decisions (agreed with the user)

- **Inline format: committed animated GIF; source mp4 stays in `bin/`.** GitHub renders inline video only for user-attachments URLs (which cannot be uploaded via API/`gh` — a manual browser step, rejected as not scriptable) and shows committed video files as links (rejected). GIF is the standard README pattern and the full pipeline stays scriptable. A YouTube link renders as a card, not a player (rejected).
- **Typing is scripted** with `osascript` System Events keystrokes (user's choice): the agent cannot physically type, and this makes the recording fully repeatable. `cliclick` was rejected (not installed, extra dependency for no gain over System Events).
- **The demo never touches the real `bin/machina.db`.** `OpenStore()` (`db.go`) puts the DB next to the executable, so the target stages a copy of the binary into `bin/demo/` and the demo gets its own `machina.db` there. The whole `bin/demo/` dir is deleted on cleanup.
- **Stats history is seeded into the throwaway DB** (deterministic, fixed PRNG seed): ~40 rows over the last ~6 weeks across 4 lessons (`home-fj`, `home-all`, `top-words`, `common-words`), WPM ramping ~25→60 with small jitter, accuracy ~88→97%. On a fresh DB the Stats graph would be empty (the demo's typed characters never complete a lesson, so nothing is recorded), so seeding is what makes the graph scene look like a real returning user's history. The staged DB is created by briefly launching the staged binary and killing it (so the schema always matches `db.go` — replicating the migration SQL in the seeder would drift), then INSERTing rows + settings via the `sqlite3` CLI.
- **Navigation uses the native Navigate menu** — AppleScript clicks native menu items reliably (`click menu item "Stats" of menu "Navigate" of menu bar item "Navigate" of menu bar 1 of process "machina"`). The method-picker toggle is a webview button with **no keyboard shortcut**, so it is clicked via the WKWebView accessibility tree (System Events UI scripting on the process); if that fails, fall back to `click at {x, y}` with window-relative coordinates (the window is a fixed 1100×780 and the picker sits centered under the keyboard) — this is the one known-fragile step, to be calibrated interactively in Step 4.
- **Recording targets the app window only** (`screencapture -v -l <CGWindowID>`), keeping the user's desktop out of frame. The window ID comes from a JXA one-liner (`ObjC.deepUnwrap($.CGWindowListCopyWindowInfo(...))`, filtered by owner name `machina` and layer 0) — no extra tooling. If `-l` with `-v` does not work on this macOS version, fall back to full-screen `-V` recording and crop with `ffmpeg` using the window bounds (points × Retina scale).
- **A Mage target, not raw shell instructions** (repo convention: add build-tool targets for workflows). New files: `demovideo.go` (`//go:build mage`) holding the target and helpers; `demovideo_test.go` mirroring `Magefile_test.go`'s tag and fake-runner pattern. `Magefile.go` itself is untouched.

Relevant files: `Magefile.go` (target conventions, `runCommand` hook, `readVersion`), `Magefile_test.go` (build tag + `fakeRunner`/`withRunner` test pattern), `db.go` (`OpenStore` DB-next-to-exe behavior, schema/migrations), `results.go` (`results` columns: `lesson_id, completed_at, accuracy_pct, wpm, error_count, correct_count, total_count, elapsed_ms`, ms timestamps), `frontend/src/lib/curriculum/lessons.ts` (`LESSONS` catalog, `home-fj` text `fff jjj fjf jfj fjfj jfjf fjjj jjjf fjfj jffj`, `DEFAULT_LESSON`), `frontend/src/lib/keyboard/MethodPicker.svelte` (Regular/Alternative/Mozey buttons, no shortcut), `frontend/src/App.svelte` (settings keys `page`, `lesson_id`, `finger_method`, `exercise_state`; pages `tutor`/`lessons`/`stats`), `main.go` (window 1100×780, title "machina", fixed-size), `README.md` (embed target), `AGENTS.md` (binaries only under `bin/`; README deviation-table rule).

## Constraints

- **No changes to app code** — zero diffs under the Go root (except `Magefile*`/new mage files) and `frontend/`. The demo is driven entirely from outside the app.
- **`bin/demo/` is disposable**: everything under it is created and removed by the target; the user's real `bin/machina.db` (and `bin/machina`) must never be modified by the target (the staged binary is a copy).
- **Committed artifacts**: only `docs/demo.gif` plus the new `.go` files. The GIF is documentation, not a build artifact — allowed outside `bin/` per the intent of `AGENTS.md`'s "binaries only under `bin/`" rule. The `.mov`/`.mp4` stay under `bin/` (already gitignored). Do not `git add` anything — the user commits.
- **macOS-only target**: guard with `runtime.GOOS == "darwin"` and fail with a clear message otherwise (the repo's other targets cross-compile, but the recording needs a GUI, screen capture, and AppleScript).
- **Prerequisite checks with actionable errors**: `ffmpeg`, `sqlite3`, `screencapture`, `osascript` must exist; screencapture output must be non-empty or the target fails explaining the macOS Screen Recording permission (System Settings → Privacy & Security → Screen Recording, granted to the terminal host running mage); keystroke failures point at Accessibility permission.
- **Determinism**: seeded history uses a fixed PRNG seed so every regeneration produces the same dataset (for a given "now"); keystroke script and timings are constants in `demovideo.go`.
- **GIF budget**: ≤ ~5 MB, ~12 fps, downscaled to 800 px wide (window is 1100×780), infinite loop, palette-optimized (`palettegen`/`paletteuse`). Drop fps/width first if over budget; do not shorten the scenes.
- **No new Go or frontend dependencies.** Tools used are the already-present `ffmpeg`, `sqlite3`, `osascript`, `screencapture`.
- `frontend/bindings/` is generated and not committed — irrelevant here (no binding changes).

## Plan

- [x] Step 1 — Red: create `demovideo_test.go` (`//go:build mage`, same package) with failing tests for the pure helpers of `demovideo.go` (to be created in Step 2). (a) `seedHistory(now time.Time) []seedResult`: deterministic (same `now` ⇒ identical output), ~40 rows, timestamps spread over the last ~6 weeks ending before `now`, non-decreasing time order, WPM ramps ~25→60 within ±5 jitter per step, accuracy within [88, 97], `lessonID`s only from {`home-fj`, `home-all`, `top-words`, `common-words`}, and every row's counts consistent (`errorCount + correctCount == totalCount`, `elapsedMs` plausible for the WPM). (b) `seedSQL(rows []seedResult, now time.Time) string`: INSERT statements for the `results` table matching `results.go`'s column order, plus settings upserts `page=tutor`, `lesson_id=home-fj`, `finger_method=regular`, plus `DELETE FROM settings WHERE key='exercise_state'`; deterministic. (c) `typingScript(text string, settleDelay time.Duration, perCharDelay time.Duration) string`: an AppleScript body that types `text` one character at a time (`keystroke "c"` per char, `delay` = perCharDelay in seconds between them, space via `keystroke " "` — with key code 49 as the noted fallback), preceded by an initial `delay` = settleDelay. (d) `demoSteps(...)`/step model: returns the ordered step descriptors of the pipeline with their command args, asserting in tests that: the staged dir is under `bin/demo/`, the DB path is `bin/demo/machina.db`, `docs/demo.gif` is the publish destination, the recording step carries the scene-duration constant, and the last steps kill the staged app and remove `bin/demo/`. Run `go test -tags mage .` — red (compile failure).
- [x] Step 2 — Green: create `demovideo.go` (`//go:build mage`) implementing the helpers above so the tests pass. Constants at the top: `demoDir = bin/demo`, staged binary/db paths, scene durations (settle ~1.2 s, per-char delay ~140 ms, typed snippets `fff jjj fjf` / `fjfj jfjf`, menu holds ~2 s lessons / ~2.8 s stats, total record ~13 s), GIF tuning (`fps 12`, `width 800`), and the fixed PRNG seed. Run `go test -tags mage .` — green.
- [x] Step 3 — Wire the executor: `DemoVideo()` in `demovideo.go` as the Mage target (runs as `mage demovideo`): darwin guard; prereq checks; then execute the steps via `runCommand` (per Magefile.go convention) in order — `wails3 build` (unless `bin/machina` already exists, to keep reruns quick; document the behavior); stage `bin/demo/`; warm-launch the staged binary, wait ~2 s, `pkill -f bin/demo/machina` (the pattern is path-specific so the real app is untouched); seed `bin/demo/machina.db` via `sqlite3` with `seedSQL` piped in; launch the staged binary in the background; bring it frontmost and position its window via System Events (`set frontmost of process "machina" to true`, `set position of window "machina" to {40, 40}`); get the window's CGWindowID via the JXA one-liner (filter owner `machina`, layer 0); start the keystroke script in the background (it opens with the settle delay); run `screencapture -v -l <id> -V <dur> bin/demo/demo.mov`; wait for the script; kill the staged app; `ffmpeg` convert `.mov` → `bin/demo.mp4` (h264, for GitHub user-attachment use) and → `docs/demo.gif` (two-pass palette, fps/width constants, `-loop 0`); `rm -rf bin/demo/`. Any step failure surfaces the step name and a hint (permission text for capture/keystroke steps). `go test -tags mage .` still green; `mage -l` lists `demovideo`.
- [x] Step 4 — Record and calibrate (interactive, needs the GUI): run `mage demovideo`. Grant Screen Recording and Accessibility permissions to the terminal host when macOS prompts. Verify `screencapture -v -l <id>` actually captures the window (if the recording is black/missing or `-l`+`-v` misbehaves, switch to the full-screen-record + `ffmpeg`-crop fallback from the Context). Calibrate the Alternative-button click: try System Events UI scripting on the webview's buttons first; if the webview is not exposed, use `click at {x, y}` with coordinates computed from the window position plus fixed offsets (centered column under the keyboard at 1100×780), stored as constants, adjusted until the click lands. Adjust scene timing constants if scenes clip or drag. Re-run until the produced GIF shows all three scenes cleanly. Record what worked under Deviations & notes.
- [x] Step 5 — Tune and commit the GIF: check `docs/demo.gif` size ≤ ~5 MB and readability (zone highlights and finger label legible at 800 px); if over budget lower fps to 10, then width to 720, and regenerate. Leave the final GIF at `docs/demo.gif` (the user commits it).
- [x] Step 6 — README: embed the GIF under the intro paragraph, above Quick Start: `![machina typing tutor demo](docs/demo.gif)`. Add a short **Demo video** note (fits the Mage workflow area of the README): what `mage demovideo` does (macOS only, rebuilds, stages a throwaway DB with seeded history, records scripted typing with the method toggle and menu navigation, writes `docs/demo.gif` + `bin/demo.mp4`), and the one-time Screen Recording + Accessibility permission requirement. No new row in the "workflows that differ from standard Wails" table — this workflow is not a Node-vs-Deno deviation; the note documents it instead.

## Validation

```sh
# from $PRO_PATH/machina (unit tests for the mage helpers and step model)
go test -tags mage .
```

All tests pass, including the new `demovideo_test.go` (seed determinism, SQL/script contents, step ordering, demo paths under `bin/demo/`, publish path `docs/demo.gif`).

```sh
mage -l
```

Lists `demovideo` alongside the existing targets.

```sh
mage demovideo
ls -la docs/demo.gif bin/demo.mp4
ffprobe -v error -show_entries format=duration -of default=nw=1 bin/demo.mp4
```

The run completes end-to-end; `docs/demo.gif` exists and is ≤ ~5 MB; the mp4 is ~13 s.

Manual checks (watch the GIF / mp4 full size):

- Typing scene: characters appear in the exercise with per-key highlight on the on-screen keyboard and the finger-zone/label hint updating.
- The zone highlight and finger label visibly switch when Alternative is clicked mid-typing.
- Lessons page card is shown for ~2 s; Stats page shows the seeded upward-trending graph and the recent-runs table for ~3 s.
- The user's real `bin/machina.db` is unchanged (mtime and contents) and `bin/demo/` is gone after the run.
- On GitHub (after the user pushes): the GIF renders at the top of the README.

## Deviations & notes

Implemented 2026-12-12. All six steps done; `mage demovideo` runs end-to-end and produced the committed `docs/demo.gif` (12.85 s, ~1.0 MB, 800×567, 12 fps) plus `bin/demo.mp4` (504 KB). Changes relative to the plan, in discovery order:

- **Skip-build check hardened**: `bin/machina` is wails3's default output for whichever platform was built last (it was a stale Linux ELF from `mage buildlinux`), so "exists ⇒ skip build" was wrong. `demoNeedsBuild` now runs `file -b` and only skips the build for Mach-O binaries.
- **pkill tolerance**: pkill defaults to SIGTERM, so background `Wait()` errors read "signal: terminated"; the ignore list accepts both terminated and killed.
- **Window-id lookup replaced with region recording**: the JXA `CGWindowListCopyWindowInfo` approach segfaulted (`ObjC.deepUnwrap` on the CFArray), and `screencapture -V -l <id>` silently ignores `-l` (it records the full display). The pipeline now records the fixed screen region where the `focus` step parks the window: `screencapture -V 13 -R40,40,1100,780`. The `winid` step and the captureOut/{winid} machinery were dropped; region still captures only the app because the focus step's `set frontmost` also switches the active Space to the one holding the window. Caveat documented in the README: nothing may overlap the window rect during the 13 s recording.
- **Alternative-button click calibrated via the accessibility tree**: System Events exposes the webview's buttons — the Alternative button reports screen position/size (532,755 / 92×32 with the window at {40,40}), giving window-relative offsets (538, 731). `click at` at those coordinates resolved to `button Alternative of … window machina` and toggled the method (verified end-to-end through the persisted `finger_method` setting in the staged DB). No coordinate fallback was needed.
- **osascript invocation**: splitting a multi-line script into one `-e` per line produces a syntax error ("Expected end of line"); a single `-e` with embedded newlines works. `osascriptArgs` was removed.
- **Settle delay raised 1.2 s → 2 s**: with a 1 s settle the first scripted keystroke race produced a stray phantom keystroke (an extra leading space) that misaligned the whole typed run; at 2 s the typing is clean.
- **Typing part 2 changed to the exact continuation** (` jfj fjfj`) of the `home-fj` text instead of the unrelated `fjfj jfjf`, so every typed character renders green (the original produced one red error char mid-demo).
- **GIF under budget on the first try** (~1.0 MB < 5 MB): no fps/width reduction needed.
- **Permissions workflow** (the reason this session needed grants): the permissions attach to the *host app running mage* (Zed's agent terminal here), are per-app and persistent — there is no per-thread scope. For this implementation the user granted Automation → System Events, Accessibility, and Screen Recording to Zed, and asked that they be revoked after recording: `tccutil reset AppleEvents dev.zed.Zed`, `tccutil reset Accessibility dev.zed.Zed`, `tccutil reset ScreenCapture dev.zed.Zed`. Future re-recordings can either re-grant briefly or run `mage demovideo` from Terminal.app with the grants attached there instead (see the README Demo video section).
- **2026-12-12 re-record (follow-up request)**: demo content changed to the Common words lesson, typing `the sun is up and the day is hot` (typing part 2 = ` and the day is hot`, still an exact continuation), seed settings `lesson_id=common-words`, record duration 13 s → 16 s (32 keystrokes ≈ +1.7 s of delays). Tests updated to the new constants. The first common-words run produced an all-red typed region in the GIF (every char `correct: false`); a faithful manual replication of the exact script (same System Events wrapper, 140 ms per-char delay, Alternative click, concurrent `screencapture`) was all-green, and an immediate `mage demovideo` re-run was clean — root cause never identified, treated as a transient environment fluke (likely stale window/focus state from the preceding permission-less failed run). Re-run `mage demovideo` if a recording ever comes out wrong before touching the pipeline.
- **Permission management targets added**: `recordingPermsGrant`/`recordingPermsRevoke` (`permissions.go`/`permissions_test.go`) — checks (System Events probe, `AXIsProcessTrusted` via JXA, `CGPreflightScreenCaptureAccess` via a Swift one-liner; the JXA bridge does not expose that C function) and pane-openers (x-apple.systempreferences deep links). Both are host-relative: they detect the app hosting the terminal from the process chain, including server-style terminals (iTerm2 3.7+ `iTermServer` — vendor resolved from the server path and matched against running `.app` binaries); ambiguity or no-match aborts, and `PERMS_HOST_BUNDLE=<bundle-id>` pins the host explicitly. Revoke = `tccutil reset` ×3 for the detected host.
