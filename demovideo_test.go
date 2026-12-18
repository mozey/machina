//go:build mage

package main

import (
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// Fixed wall clock for every test: 2026-12-12 12:00 UTC. Determinism of the
// seeded history is relative to this instant.
var demoNow = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

// stepIndex returns the position of the named step in the pipeline, failing
// the test when absent or duplicated.
func stepIndex(t *testing.T, steps []demoStep, name string) int {
	t.Helper()
	found := -1
	for i, s := range steps {
		if s.name == name {
			if found != -1 {
				t.Fatalf("step %q appears twice", name)
			}
			found = i
		}
	}
	if found == -1 {
		t.Fatalf("step %q not found in pipeline %v", name, stepNames(steps))
	}
	return found
}

func stepNames(steps []demoStep) []string {
	out := make([]string, 0, len(steps))
	for _, s := range steps {
		out = append(out, s.name)
	}
	return out
}

func TestSeedHistoryDeterministic(t *testing.T) {
	a := seedHistory(demoNow)
	b := seedHistory(demoNow)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("seedHistory is not deterministic for a fixed now")
	}
}

func TestSeedHistoryContent(t *testing.T) {
	rows := seedHistory(demoNow)

	if len(rows) != 42 {
		t.Fatalf("got %d rows, want 42", len(rows))
	}

	allowed := map[string]bool{
		"home-fj": true, "home-all": true, "top-words": true, "common-words": true,
	}
	var prevAt int64
	var prevWPM int
	sixWeeks := 42 * 24 * time.Hour
	for i, r := range rows {
		if !allowed[r.LessonID] {
			t.Fatalf("row %d has lesson %q, not in the allowed set", i, r.LessonID)
		}
		if r.CompletedAt >= demoNow.UnixMilli() {
			t.Fatalf("row %d timestamp %d is not before now", i, r.CompletedAt)
		}
		if r.CompletedAt <= demoNow.Add(-sixWeeks-time.Hour).UnixMilli() {
			t.Fatalf("row %d timestamp %d is older than ~6 weeks", i, r.CompletedAt)
		}
		if i > 0 && r.CompletedAt < prevAt {
			t.Fatalf("row %d timestamp %d < previous %d", i, r.CompletedAt, prevAt)
		}
		if r.AccuracyPct < 88 || r.AccuracyPct > 97 {
			t.Fatalf("row %d accuracy %v outside [88, 97]", i, r.AccuracyPct)
		}
		if r.ErrorCount+r.CorrectCount != r.TotalCount {
			t.Fatalf("row %d counts inconsistent: %d+%d != %d",
				i, r.ErrorCount, r.CorrectCount, r.TotalCount)
		}
		// WPM derived from the counts must match the stored WPM (the app
		// computes WPM the same way from correct chars and elapsed time).
		recomputed := math.Round(float64(r.CorrectCount) * 60000 / (5 * float64(r.ElapsedMs)))
		if math.Abs(recomputed-float64(r.WPM)) > 3 {
			t.Fatalf("row %d WPM %d inconsistent with counts (recomputed %.0f, elapsed %d)",
				i, r.WPM, recomputed, r.ElapsedMs)
		}
		if i > 0 && math.Abs(float64(r.WPM-prevWPM)) > 10 {
			t.Fatalf("row %d WPM jumps by more than 10: %d -> %d", i, prevWPM, r.WPM)
		}
		prevAt, prevWPM = r.CompletedAt, r.WPM
	}

	if rows[0].WPM < 20 || rows[0].WPM > 30 {
		t.Fatalf("first row WPM %d outside the ~25 start range", rows[0].WPM)
	}
	if rows[len(rows)-1].WPM < 55 || rows[len(rows)-1].WPM > 65 {
		t.Fatalf("last row WPM %d outside the ~60 end range", rows[len(rows)-1].WPM)
	}
}

func TestSeedSQL(t *testing.T) {
	rows := seedHistory(demoNow)
	sql := seedSQL(rows, demoNow)
	again := seedSQL(rows, demoNow)
	if sql != again {
		t.Fatal("seedSQL is not deterministic")
	}

	if n := strings.Count(sql, "INSERT INTO results"); n != len(rows) {
		t.Fatalf("got %d results INSERTs, want %d", n, len(rows))
	}
	for _, id := range []string{"home-fj", "home-all", "top-words", "common-words"} {
		if !strings.Contains(sql, id) {
			t.Fatalf("seed SQL has no row for lesson %q", id)
		}
	}
	for _, want := range []string{
		"INSERT OR REPLACE INTO settings (key, value) VALUES ('page', 'tutor')",
		"INSERT OR REPLACE INTO settings (key, value) VALUES ('lesson_id', 'common-words')",
		"INSERT OR REPLACE INTO settings (key, value) VALUES ('finger_method', 'regular')",
		"DELETE FROM settings WHERE key = 'exercise_state'",
	} {
		if !strings.Contains(sql, want) {
			t.Fatalf("seed SQL missing %q", want)
		}
	}
	// Column order must match results.go's INSERT (lesson_id first, elapsed_ms last).
	insert := sql[strings.Index(sql, "INSERT INTO results"):]
	head := insert[:strings.Index(insert, ")")]
	want := "INSERT INTO results (lesson_id, completed_at, accuracy_pct, wpm, error_count, correct_count, total_count, elapsed_ms"
	if head != want {
		t.Fatalf("results INSERT columns mismatch:\n got %q\nwant %q", head, want)
	}
}

func TestTypingScript(t *testing.T) {
	script := typingScript("ab c", 1200*time.Millisecond, 140*time.Millisecond)

	lines := strings.Split(script, "\n")
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "delay 1.2") {
		t.Fatalf("script must start with the settle delay, got %q", script)
	}

	// Characters appear in order, each followed by the per-character delay.
	// The space is typed as a keystroke too.
	want := []string{`keystroke "a"`, `keystroke "b"`, `keystroke " "`, `keystroke "c"`}
	pos := 0
	for _, w := range want {
		idx := strings.Index(script[pos:], w)
		if idx == -1 {
			t.Fatalf("script missing %q:\n%s", w, script)
		}
		pos += idx + len(w)
	}
	if !strings.Contains(script, "delay 0.14") {
		t.Fatalf("script missing per-character delay 0.14:\n%s", script)
	}
	if strings.Contains(script, `keystroke "ab"`) {
		t.Fatal("script must type one character per keystroke, not strings")
	}
}

func TestDemoNeedsBuild(t *testing.T) {
	// Missing binary needs a build.
	if !demoNeedsBuild(t.TempDir() + "/machina") {
		t.Fatal("missing binary should need a build")
	}
	// bin/machina is wails3's default output for the last-built platform, so
	// a stale non-macOS binary (e.g. the Linux ELF from buildlinux) must not
	// be mistaken for a runnable macOS build.
	stale := t.TempDir() + "/machina"
	if err := os.WriteFile(stale, []byte("not a mach-o file"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !demoNeedsBuild(stale) {
		t.Fatal("non-Mach-O binary should need a build")
	}
}

func TestDemoSteps(t *testing.T) {
	cfg := defaultDemoConfig(demoNow)
	steps := demoSteps(cfg)

	// Ordering of the pipeline: staging happens before seeding, seeding
	// before the recorded launch, recording before encoding, and the staged
	// app is killed and bin/demo removed last.
	order := []string{
		"build", "clean-stage", "make-stage", "make-docs", "stage", "warm-launch",
		"warm-wait", "warm-kill", "seed", "launch", "launch-wait", "focus",
		"type", "record", "mp4", "palette", "gif", "kill", "cleanup",
	}
	last := -1
	for _, name := range order {
		idx := stepIndex(t, steps, name)
		if idx <= last {
			t.Fatalf("step %q (index %d) is out of order (previous %d)", name, idx, last)
		}
		last = idx
	}

	byName := func(name string) demoStep {
		return steps[stepIndex(t, steps, name)]
	}

	// Staging paths are all under bin/demo and never touch the real binary/db.
	stage := byName("stage")
	if stage.cmd != "cp" || stage.args[len(stage.args)-1] != cfg.StagedBin {
		t.Fatalf("stage step must copy into %q, got %v", cfg.StagedBin, stage.args)
	}
	if cfg.Dir != "bin/demo" || cfg.StagedBin != "bin/demo/machina" || cfg.StagedDB != "bin/demo/machina.db" {
		t.Fatalf("demo paths must live under bin/demo, got %q / %q / %q",
			cfg.Dir, cfg.StagedBin, cfg.StagedDB)
	}

	// Launch steps must point the staged app at the staged DB via the env
	// override, so it never creates or seeds the real user config db.
	for _, name := range []string{"warm-launch", "launch"} {
		s := byName(name)
		if !slices.Contains(s.env, "MACHINA_DB="+cfg.StagedDB) {
			t.Fatalf("%s step must set MACHINA_DB=%q in its environment, got %v", name, cfg.StagedDB, s.env)
		}
	}
	// No other step needs an environment override.
	for _, s := range steps {
		switch s.name {
		case "warm-launch", "launch":
		default:
			if s.env != nil {
				t.Errorf("step %q sets an environment but should not: %v", s.name, s.env)
			}
		}
	}

	// Kill steps target the staged binary path only (never a bare process
	// name, which would also match the user's real app).
	for _, name := range []string{"warm-kill", "kill"} {
		k := byName(name)
		if k.cmd != "pkill" || !strings.Contains(strings.Join(k.args, " "), "bin/demo/machina") {
			t.Fatalf("%s step must pkill the staged path, got %v", name, k.args)
		}
	}

	// The seed step pipes the generated SQL into the staged DB.
	seed := byName("seed")
	if seed.cmd != "sqlite3" || seed.args[len(seed.args)-1] != cfg.StagedDB {
		t.Fatalf("seed step must write to %q, got %v", cfg.StagedDB, seed.args)
	}
	if !strings.Contains(seed.stdin, "INSERT INTO results") {
		t.Fatal("seed step has no seed SQL piped in")
	}

	// Recording carries the scene-duration constant, records the parked
	// window region, and lands on the mp4/gif destinations.
	record := byName("record")
	joined := strings.Join(record.args, " ")
	if !strings.Contains(joined, "16") {
		t.Fatalf("record step missing the %v scene duration, got %v", cfg.RecordDur, record.args)
	}
	if !strings.Contains(joined, "-R40,40,1100,780") {
		t.Fatalf("record step missing the window region, got %v", record.args)
	}
	if record.args[len(record.args)-1] != cfg.MovPath {
		t.Fatalf("record step must write %q, got %v", cfg.MovPath, record.args)
	}
	gif := byName("gif")
	if gif.args[len(gif.args)-1] != "docs/demo.gif" {
		t.Fatalf("gif step must publish to docs/demo.gif, got %v", gif.args)
	}
	cleanup := byName("cleanup")
	if !reflect.DeepEqual(cleanup.args, []string{"-rf", "bin/demo"}) {
		t.Fatalf("cleanup must remove bin/demo only, got %v", cleanup.args)
	}
}
