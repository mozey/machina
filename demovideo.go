//go:build mage

package main

// DemoVideo automates recording the README demo GIF: it stages a throwaway
// copy of the app with a seeded database, drives it with scripted keystrokes
// and native-menu clicks, records the app window with screencapture, and
// encodes the recording to docs/demo.gif plus a full-quality bin/demo.mp4.
//
// Run with "mage demovideo". macOS only. First run asks for Screen Recording
// and Accessibility permission for the terminal host running mage.

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Pipeline knobs. All times look natural at these values; RecordDur must
// exceed the interaction script's total duration (sum of every delay below).
const (
	// Screen rectangle the app window is parked in by the focus step (window
	// is a fixed 1100x780 per main.go), and what screencapture records.
	demoWinX = 40
	demoWinY = 40
	demoWinW = 1100
	demoWinH = 780

	demoRecordDur   = 16 * time.Second
	demoSettle      = 2 * time.Second         // idle before the first keystroke (also lets the webview settle; a shorter settle produced a stray phantom keystroke)
	demoPerChar     = 140 * time.Millisecond  // pause between typed characters
	demoPauseMid    = 500 * time.Millisecond  // pause around the method toggle
	demoLessonsHold = 2 * time.Second         // hold on the Lessons page
	demoStatsHold   = 2800 * time.Millisecond // hold on the Stats page
	demoTyping1     = "the sun is up"         // common-words lesson text prefix
	demoTyping2     = " and the day is hot"   // exact continuation, so every char renders green
	demoWarmWait    = 2 * time.Second         // let the staged app create its DB
	demoLaunchWait  = 3 * time.Second         // let the window appear before recording
	demoGIFFPS      = 12
	demoGIFWidth    = 800
	demoSeedRows    = 42 // one run per day over the last ~6 weeks
	demoSeedDays    = 42
	demoSeedPRNG    = 20261212 // fixed seed: same now => same dataset
	// Offset of the Alternative button's center from the window's top-left,
	// in window points, calibrated from the webview accessibility tree
	// (button at screen 532,755 size 92x32 with the window parked at {40,40}).
	// The picker is a webview button with no keyboard shortcut, so the script
	// clicks at window position + these offsets.
	demoAltClickXOffset = 538
	demoAltClickYOffset = 731
)

// demoConfig collects every path and timing the pipeline needs, so tests can
// assert on the real values used in production.
type demoConfig struct {
	Now time.Time

	Dir       string // throwaway staging dir, removed at the end
	SourceBin string // production binary produced by wails3 build
	StagedBin string // copy of SourceBin the demo actually runs
	StagedDB  string // demo DB created next to StagedBin
	MovPath   string // screencapture output (stays under bin/, gitignored)
	MP4Path   string // full-quality keepable recording (gitignored)
	GIFPath   string // published GIF, embedded in the README
	DocsDir   string // parent of GIFPath, created if missing

	RecordDur   time.Duration
	Settle      time.Duration
	PerChar     time.Duration
	PauseMid    time.Duration
	LessonsHold time.Duration
	StatsHold   time.Duration
	WarmWait    time.Duration
	LaunchWait  time.Duration

	GIFFPS   int
	GIFWidth int

	Typing1 string
	Typing2 string
}

func defaultDemoConfig(now time.Time) demoConfig {
	return demoConfig{
		Now:         now,
		Dir:         "bin/demo",
		SourceBin:   "bin/machina",
		StagedBin:   "bin/demo/machina",
		StagedDB:    "bin/demo/machina.db",
		MovPath:     "bin/demo/demo.mov",
		MP4Path:     "bin/demo.mp4",
		GIFPath:     "docs/demo.gif",
		DocsDir:     "docs",
		RecordDur:   demoRecordDur,
		Settle:      demoSettle,
		PerChar:     demoPerChar,
		PauseMid:    demoPauseMid,
		LessonsHold: demoLessonsHold,
		StatsHold:   demoStatsHold,
		WarmWait:    demoWarmWait,
		LaunchWait:  demoLaunchWait,
		GIFFPS:      demoGIFFPS,
		GIFWidth:    demoGIFWidth,
		Typing1:     demoTyping1,
		Typing2:     demoTyping2,
	}
}

// seedResult is one row of the seeded stats history, mirroring the results
// table columns in results.go.
type seedResult struct {
	LessonID     string
	CompletedAt  int64 // unix ms
	AccuracyPct  float64
	WPM          int
	ErrorCount   int
	CorrectCount int
	TotalCount   int
	ElapsedMs    int64
}

// seedHistory generates a deterministic ~6-week practice history: one run per
// day across four lessons, WPM ramping ~25 -> ~60 and accuracy ~88 -> ~97
// with small jitter, so the Stats graph looks like a real returning user's.
func seedHistory(now time.Time) []seedResult {
	rng := rand.New(rand.NewSource(demoSeedPRNG))
	lessons := []string{"home-fj", "home-all", "top-words", "common-words"}

	const startWPM, endWPM = 25.0, 60.0
	const startAcc, endAcc = 88.0, 97.0
	wpmStep := (endWPM - startWPM) / float64(demoSeedRows-1)
	accStep := (endAcc - startAcc) / float64(demoSeedRows-1)

	base := now.Add(-demoSeedDays * 24 * time.Hour)
	rows := make([]seedResult, 0, demoSeedRows)
	for i := 0; i < demoSeedRows; i++ {
		wpm := clamp(startWPM+wpmStep*float64(i)+jitter(rng, 2.5), 20, 65)
		acc := clamp(startAcc+accStep*float64(i)+jitter(rng, 1.0), 88, 97)
		elapsed := int64(45000 + rng.Intn(20000)) // 45-65 s per run

		// The app computes WPM from correct chars and elapsed time
		// (correctChars/5 per minute), so derive counts to match the WPM.
		correct := int(math.Round(wpm * float64(elapsed) / 12000))
		errors := int(math.Round(float64(correct) * (100 - acc) / acc))
		total := correct + errors

		completedAt := base.Add(time.Duration(i)*24*time.Hour + time.Duration(rng.Intn(20))*time.Hour)
		rows = append(rows, seedResult{
			LessonID:     lessons[i%len(lessons)],
			CompletedAt:  completedAt.UnixMilli(),
			AccuracyPct:  math.Round(acc*10) / 10,
			WPM:          int(math.Round(wpm)),
			ErrorCount:   errors,
			CorrectCount: correct,
			TotalCount:   total,
			ElapsedMs:    elapsed,
		})
	}
	return rows
}

func jitter(rng *rand.Rand, amp float64) float64 {
	return (rng.Float64()*2 - 1) * amp
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// seedSQL renders the SQL piped into sqlite3 to prepare the demo DB: the
// seeded history plus UI-state settings that make the app open exactly where
// the demo expects (tutor page, home-fj lesson, regular positioning, no
// half-finished exercise).
func seedSQL(rows []seedResult, now time.Time) string {
	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b,
			"INSERT INTO results (lesson_id, completed_at, accuracy_pct, wpm, error_count, correct_count, total_count, elapsed_ms) VALUES ('%s', %d, %s, %d, %d, %d, %d, %d);\n",
			r.LessonID, r.CompletedAt,
			strconv.FormatFloat(r.AccuracyPct, 'f', 1, 64),
			r.WPM, r.ErrorCount, r.CorrectCount, r.TotalCount, r.ElapsedMs,
		)
	}
	b.WriteString("DELETE FROM settings WHERE key = 'exercise_state';\n")
	b.WriteString("INSERT OR REPLACE INTO settings (key, value) VALUES ('page', 'tutor');\n")
	b.WriteString("INSERT OR REPLACE INTO settings (key, value) VALUES ('lesson_id', 'common-words');\n")
	b.WriteString("INSERT OR REPLACE INTO settings (key, value) VALUES ('finger_method', 'regular');\n")
	return b.String()
}

// delayLine renders an AppleScript delay statement; empty for zero.
func delayLine(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	return "delay " + strconv.FormatFloat(d.Seconds(), 'f', -1, 64)
}

// typingScript renders the AppleScript statements that type text one
// character at a time, preceded by an initial settle delay. The statements
// assume they run inside a `tell application "System Events"` block.
func typingScript(text string, settleDelay, perCharDelay time.Duration) string {
	var b strings.Builder
	if d := delayLine(settleDelay); d != "" {
		b.WriteString(d + "\n")
	}
	for _, ch := range text {
		b.WriteString("keystroke " + appleChar(ch) + "\n")
		if d := delayLine(perCharDelay); d != "" {
			b.WriteString(d + "\n")
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// appleChar quotes a rune for a keystroke statement.
func appleChar(ch rune) string {
	switch ch {
	case '"':
		return `"\""`
	case '\\':
		return `"\\"`
	default:
		return `"` + string(ch) + `"`
	}
}

// clickAlternativeScript renders the statements that click the Alternative
// button on the method picker: a click at window-relative offsets (the picker
// is a webview button with no keyboard shortcut; offsets calibrated from its
// accessibility position). System Events reports the window position in the
// same screen coordinates as `click at`.
func clickAlternativeScript(xOffset, yOffset int) string {
	return fmt.Sprintf(
		"set p to position of window 1\nclick at {((item 1 of p) + %d), ((item 2 of p) + %d)}",
		xOffset, yOffset,
	)
}

// interactionScript renders the full scripted demo session, wrapped for
// System Events: settle, type with regular positioning, toggle Alternative
// mid-run, keep typing, then navigate to Lessons and Stats via the app menu.
func interactionScript(cfg demoConfig) string {
	var b strings.Builder
	b.WriteString(`tell application "System Events" to tell process "machina"` + "\n")
	b.WriteString("\tset frontmost to true\n")
	writeIndented(&b, typingScript(cfg.Typing1, cfg.Settle, cfg.PerChar))
	writeIndented(&b, clickAlternativeScript(demoAltClickXOffset, demoAltClickYOffset))
	writeIndented(&b, delayLine(cfg.PauseMid))
	writeIndented(&b, typingScript(cfg.Typing2, cfg.PauseMid, cfg.PerChar))
	writeIndented(&b, delayLine(500*time.Millisecond))
	b.WriteString("\tclick menu item \"Lessons\" of menu 1 of menu bar item \"Navigate\" of menu bar 1\n")
	writeIndented(&b, delayLine(cfg.LessonsHold))
	b.WriteString("\tclick menu item \"Stats\" of menu 1 of menu bar item \"Navigate\" of menu bar 1\n")
	writeIndented(&b, delayLine(cfg.StatsHold))
	b.WriteString("end tell\n")
	return b.String()
}

func writeIndented(b *strings.Builder, block string) {
	if block == "" {
		return
	}
	for _, line := range strings.Split(block, "\n") {
		if line != "" {
			b.WriteString("\t" + line + "\n")
		}
	}
}

// focusScript brings the app frontmost and parks its window at the known
// spot screencapture records, keeping the Alternative-button offsets stable.
// Also switches the active Space to the one holding the window.
func focusScript() string {
	return fmt.Sprintf("tell application \"System Events\" to tell process \"machina\"\n"+
		"\tset frontmost to true\n"+
		"\tset position of window 1 to {%d, %d}\n"+
		"end tell", demoWinX, demoWinY)
}

// demoStep is one pipeline action the executor runs.
// Special fields: stdin pipes data (the sqlite3 seed), env replaces the child
// environment (launch steps set MACHINA_DB so the staged app never touches
// the real user config db), and background starts the process without
// waiting (launches, the interaction script).
type demoStep struct {
	name       string
	cmd        string
	args       []string
	stdin      string
	env        []string
	background bool
}

func demoSteps(cfg demoConfig) []demoStep {
	gifFilters := fmt.Sprintf("fps=%d,scale=%d:-1:flags=lanczos [x]; [x][1:v] paletteuse", cfg.GIFFPS, cfg.GIFWidth)
	return []demoStep{
		{name: "build", cmd: "wails3", args: []string{"build"}},
		{name: "clean-stage", cmd: "rm", args: []string{"-rf", cfg.Dir}},
		{name: "make-stage", cmd: "mkdir", args: []string{"-p", cfg.Dir}},
		{name: "make-docs", cmd: "mkdir", args: []string{"-p", cfg.DocsDir}},
		{name: "stage", cmd: "cp", args: []string{cfg.SourceBin, cfg.StagedBin}},
		{name: "warm-launch", cmd: cfg.StagedBin, background: true,
			env: append(os.Environ(), "MACHINA_DB="+cfg.StagedDB)},
		{name: "warm-wait", cmd: "sleep", args: []string{strconv.Itoa(int(cfg.WarmWait.Seconds()))}},
		{name: "warm-kill", cmd: "pkill", args: []string{"-f", cfg.StagedBin}},
		{name: "seed", cmd: "sqlite3", args: []string{cfg.StagedDB},
			stdin: seedSQL(seedHistory(cfg.Now), cfg.Now)},
		{name: "launch", cmd: cfg.StagedBin, background: true,
			env: append(os.Environ(), "MACHINA_DB="+cfg.StagedDB)},
		{name: "launch-wait", cmd: "sleep", args: []string{strconv.Itoa(int(cfg.LaunchWait.Seconds()))}},
		{name: "focus", cmd: "osascript", args: []string{"-e", focusScript()}},
		{name: "type", cmd: "osascript", args: []string{"-e", interactionScript(cfg)}, background: true},
		{name: "record", cmd: "screencapture",
			args: []string{"-V", strconv.Itoa(int(cfg.RecordDur.Seconds())),
				fmt.Sprintf("-R%d,%d,%d,%d", demoWinX, demoWinY, demoWinW, demoWinH), cfg.MovPath}},
		{name: "mp4", cmd: "ffmpeg", args: []string{"-y", "-i", cfg.MovPath,
			"-c:v", "libx264", "-crf", "26", "-pix_fmt", "yuv420p",
			"-movflags", "+faststart", cfg.MP4Path}},
		{name: "palette", cmd: "ffmpeg", args: []string{"-y", "-i", cfg.MovPath,
			"-vf", fmt.Sprintf("fps=%d,scale=%d:-1:flags=lanczos,palettegen", cfg.GIFFPS, cfg.GIFWidth),
			cfg.Dir + "/palette.png"}},
		{name: "gif", cmd: "ffmpeg", args: []string{"-y", "-i", cfg.MovPath,
			"-i", cfg.Dir + "/palette.png", "-lavfi", gifFilters,
			"-loop", "0", cfg.GIFPath}},
		{name: "kill", cmd: "pkill", args: []string{"-f", cfg.StagedBin}},
		{name: "cleanup", cmd: "rm", args: []string{"-rf", cfg.Dir}},
	}
}

// DemoVideo records the README demo GIF (run as "mage demovideo").
func DemoVideo() error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("demovideo needs macOS (screencapture + AppleScript); this host is %s", runtime.GOOS)
	}
	for _, tool := range []string{"wails3", "ffmpeg", "sqlite3", "screencapture", "osascript", "file"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s not found in PATH: %w", tool, err)
		}
	}

	cfg := defaultDemoConfig(time.Now())
	steps := demoSteps(cfg)
	// Skip the rebuild only when bin/machina is a macOS binary. That path is
	// wails3's default output for whichever platform was built last (e.g. the
	// Linux ELF from "mage buildlinux"), so existence alone proves nothing.
	// Delete bin/machina to force a fresh build.
	if !demoNeedsBuild(cfg.SourceBin) {
		steps = steps[1:]
	}

	bg := map[string]*exec.Cmd{}
	for _, s := range steps {
		fmt.Printf("==> %s\n", s.name)
		cmd := exec.Command(s.cmd, s.args...)
		if s.env != nil {
			cmd.Env = s.env
		}
		if s.stdin != "" {
			cmd.Stdin = strings.NewReader(s.stdin)
		}
		if s.background {
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				return fmt.Errorf("step %s: %w", s.name, err)
			}
			bg[s.name] = cmd
			continue
		}
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			if s.cmd == "pkill" && strings.Contains(err.Error(), "exit status 1") {
				// pkill exits 1 when nothing matched; the staged app may
				// already be gone, which is fine at this point.
				fmt.Printf("    %s: no staged app process matched (already stopped?)\n", s.name)
				continue
			}
			return fmt.Errorf("step %s: %w%s", s.name, err, stepHint(s))
		}
		if s.name == "record" {
			if info, err := os.Stat(cfg.MovPath); err != nil || info.Size() == 0 {
				return fmt.Errorf("step record: %s is missing or empty; grant Screen Recording permission to the terminal host running mage (System Settings > Privacy & Security > Screen Recording)", cfg.MovPath)
			}
			// The interaction script runs for less than the recording; wait
			// for it now so a keystroke-permission failure surfaces before
			// the recording is encoded into the GIF.
			if err := waitBg(bg, "type", false); err != nil {
				return fmt.Errorf("step type: %w%s", err, stepHint(demoStep{name: "type"}))
			}
		}
		if s.name == "warm-kill" {
			if err := waitBg(bg, "warm-launch", true); err != nil {
				return fmt.Errorf("step warm-launch: %w", err)
			}
		}
		if s.name == "kill" {
			if err := waitBg(bg, "launch", true); err != nil {
				return fmt.Errorf("step launch: %w", err)
			}
		}
	}
	return nil
}

// demoNeedsBuild reports whether the production binary at path must be
// rebuilt before staging: missing, unreadable, or not a Mach-O (e.g. a stale
// cross-compile output from another platform).
func demoNeedsBuild(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return true
	}
	out, err := exec.Command("file", "-b", path).Output()
	if err != nil {
		return true
	}
	return !strings.Contains(string(out), "Mach-O")
}

// waitBg waits for the named background process and removes it from the map.
// ignoreSignal tolerates the SIGTERM/SIGKILL a pkill step uses to end the
// process (pkill defaults to SIGTERM, hence "terminated" in the error).
func waitBg(bg map[string]*exec.Cmd, name string, ignoreSignal bool) error {
	c, ok := bg[name]
	if !ok {
		return nil
	}
	delete(bg, name)
	err := c.Wait()
	if err != nil && ignoreSignal &&
		(strings.Contains(err.Error(), "killed") || strings.Contains(err.Error(), "terminated")) {
		return nil
	}
	return err
}

// stepHint appends the likely fix to the most common step failures.
func stepHint(s demoStep) string {
	switch s.name {
	case "type":
		return " (keystrokes failed; grant Accessibility permission to the terminal host running mage: System Settings > Privacy & Security > Accessibility)"
	case "seed":
		return " (could not write the staged DB; did the staged app create machina.db during warm-launch?)"
	default:
		return ""
	}
}
