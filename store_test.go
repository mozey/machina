package main

import (
	"database/sql"
	"sync"
	"testing"
)

// openTestStore opens a store on a fresh temp-dir database.
func openTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := openStore(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// schemaVersion reads the stored schema_version.
func schemaVersion(t *testing.T, dbPath string) string {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	var value string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&value); err != nil {
		t.Fatalf("read schema_version: %v", err)
	}
	return value
}

// hasTable reports whether the named table exists.
func hasTable(t *testing.T, dbPath, table string) bool {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	var name string
	err = db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
	).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	return true
}

// seedV1Database creates a database holding only the v1 schema.
func seedV1Database(t *testing.T) string {
	t.Helper()
	dbPath := t.TempDir() + "/v1.db"
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create meta: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO meta (key, value) VALUES ('schema_version', '1')`); err != nil {
		t.Fatalf("seed version: %v", err)
	}
	return dbPath
}

func TestFreshDatabaseIsAtVersion4WithResultsAndSettingsTables(t *testing.T) {
	dbPath := t.TempDir() + "/fresh.db"
	store, err := openStore(dbPath)
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	defer store.Close()

	if got := schemaVersion(t, dbPath); got != "4" {
		t.Errorf("schema_version = %q, want %q", got, "4")
	}
	if !hasTable(t, dbPath, "results") {
		t.Error("results table does not exist")
	}
	if !hasTable(t, dbPath, "settings") {
		t.Error("settings table does not exist")
	}
	if !hasTable(t, dbPath, "custom_lessons") {
		t.Error("custom_lessons table does not exist")
	}
}

func TestV1DatabaseMigratesToVersion4WithResultsAndSettingsTables(t *testing.T) {
	dbPath := seedV1Database(t)
	store, err := openStore(dbPath)
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	defer store.Close()

	if got := schemaVersion(t, dbPath); got != "4" {
		t.Errorf("schema_version = %q, want %q", got, "4")
	}
	if !hasTable(t, dbPath, "results") {
		t.Error("results table does not exist")
	}
	if !hasTable(t, dbPath, "settings") {
		t.Error("settings table does not exist")
	}
	if !hasTable(t, dbPath, "custom_lessons") {
		t.Error("custom_lessons table does not exist")
	}
}

// seedV2Database creates a database at the v2 schema: meta with
// schema_version '2' and the results table.
func seedV2Database(t *testing.T) string {
	t.Helper()
	dbPath := t.TempDir() + "/v2.db"
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create meta: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO meta (key, value) VALUES ('schema_version', '2')`); err != nil {
		t.Fatalf("seed version: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		lesson_id TEXT NOT NULL,
		completed_at INTEGER NOT NULL,
		accuracy_pct REAL NOT NULL,
		wpm INTEGER NOT NULL,
		error_count INTEGER NOT NULL,
		correct_count INTEGER NOT NULL,
		total_count INTEGER NOT NULL,
		elapsed_ms INTEGER NOT NULL
	)`); err != nil {
		t.Fatalf("create results: %v", err)
	}
	return dbPath
}

func TestV2DatabaseMigratesToVersion4WithSettingsTable(t *testing.T) {
	dbPath := seedV2Database(t)
	store, err := openStore(dbPath)
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	defer store.Close()

	if got := schemaVersion(t, dbPath); got != "4" {
		t.Errorf("schema_version = %q, want %q", got, "4")
	}
	if !hasTable(t, dbPath, "settings") {
		t.Error("settings table does not exist")
	}
	if !hasTable(t, dbPath, "custom_lessons") {
		t.Error("custom_lessons table does not exist")
	}
}

func TestSettingsReturnsEmptyNonNilMapOnFreshDatabase(t *testing.T) {
	store := openTestStore(t)

	got, err := store.Settings()
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	if got == nil {
		t.Fatal("Settings = nil, want an empty non-nil map")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestSetSettingPersistsAndSettingsReturnsIt(t *testing.T) {
	store := openTestStore(t)

	if err := store.SetSetting("page", "lessons"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	if err := store.SetSetting("lesson_id", "home-fj"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}

	got, err := store.Settings()
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	if got["page"] != "lessons" {
		t.Errorf("page = %q, want %q", got["page"], "lessons")
	}
	if got["lesson_id"] != "home-fj" {
		t.Errorf("lesson_id = %q, want %q", got["lesson_id"], "home-fj")
	}
}

func TestConcurrentSetSettingWritesAllSucceed(t *testing.T) {
	store := openTestStore(t)

	// Mirrors the frontend, which fires the page and lesson_id writes in the
	// same effect run: two binding calls handled concurrently by the backend.
	const writers = 8
	const perWriter = 25
	errs := make(chan error, writers*perWriter)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			key := "page"
			if w%2 == 1 {
				key = "lesson_id"
			}
			for i := 0; i < perWriter; i++ {
				if err := store.SetSetting(key, "value"); err != nil {
					errs <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent SetSetting failed: %v", err)
	}
}

func TestSetSettingUpsertsExistingKeyWithoutDuplicateRow(t *testing.T) {
	store := openTestStore(t)

	if err := store.SetSetting("page", "tutor"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	if err := store.SetSetting("page", "stats"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}

	got, err := store.Settings()
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	if got["page"] != "stats" {
		t.Errorf("page = %q, want %q", got["page"], "stats")
	}

	var count int
	if err := store.db.QueryRow(
		`SELECT COUNT(*) FROM settings WHERE key = 'page'`,
	).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if count != 1 {
		t.Errorf("row count for key 'page' = %d, want 1", count)
	}
}

func TestRecordResultPersistsAndRecentResultsReturnsMostRecentFirst(t *testing.T) {
	store := openTestStore(t)

	results := []ExerciseResult{
		{LessonID: "home-fj", CompletedAt: 1000, AccuracyPct: 100, WPM: 20, ErrorCount: 0, CorrectCount: 46, TotalCount: 46, ElapsedMs: 138000},
		{LessonID: "home-fj", CompletedAt: 2000, AccuracyPct: 95.7, WPM: 30, ErrorCount: 2, CorrectCount: 44, TotalCount: 46, ElapsedMs: 92000},
		{LessonID: "top-reach", CompletedAt: 3000, AccuracyPct: 90, WPM: 25, ErrorCount: 5, CorrectCount: 60, TotalCount: 65, ElapsedMs: 120000},
	}
	for _, r := range results {
		if err := store.RecordResult(r); err != nil {
			t.Fatalf("RecordResult: %v", err)
		}
	}

	got, err := store.RecentResults(2)
	if err != nil {
		t.Fatalf("RecentResults: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].CompletedAt != 3000 || got[0].LessonID != "top-reach" {
		t.Errorf("first = %+v, want the top-reach run at 3000", got[0])
	}
	if got[1].CompletedAt != 2000 || got[1].LessonID != "home-fj" {
		t.Errorf("second = %+v, want the home-fj run at 2000", got[1])
	}
	if got[0].WPM != 25 || got[0].AccuracyPct != 90 || got[0].ErrorCount != 5 {
		t.Errorf("first fields = %+v, want the recorded values", got[0])
	}
}

func TestBestResultsReturnsHighestWPMPerLessonWithLatestTieBreak(t *testing.T) {
	store := openTestStore(t)

	results := []ExerciseResult{
		{LessonID: "home-fj", CompletedAt: 1000, AccuracyPct: 100, WPM: 20},
		{LessonID: "home-fj", CompletedAt: 2000, AccuracyPct: 95.7, WPM: 30},
		// Ties the 30 WPM run; the later run (4000) must win.
		{LessonID: "home-fj", CompletedAt: 4000, AccuracyPct: 92, WPM: 30},
		{LessonID: "top-reach", CompletedAt: 3000, AccuracyPct: 90, WPM: 25},
	}
	for _, r := range results {
		if err := store.RecordResult(r); err != nil {
			t.Fatalf("RecordResult: %v", err)
		}
	}

	got, err := store.BestResults()
	if err != nil {
		t.Fatalf("BestResults: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2 (one per lesson)", len(got))
	}
	byLesson := map[string]LessonBest{}
	for _, b := range got {
		byLesson[b.LessonID] = b
	}
	homeFj := byLesson["home-fj"]
	if homeFj.WPM != 30 || homeFj.CompletedAt != 4000 || homeFj.AccuracyPct != 92 {
		t.Errorf("home-fj best = %+v, want the 30 WPM run at 4000", homeFj)
	}
	topReach := byLesson["top-reach"]
	if topReach.WPM != 25 || topReach.CompletedAt != 3000 {
		t.Errorf("top-reach best = %+v, want the 25 WPM run at 3000", topReach)
	}
	if _, ok := byLesson["no-such-lesson"]; ok {
		t.Error("BestResults returned an entry for a lesson with no results")
	}
}
