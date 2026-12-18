package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// unsetMACHINA_DB unsets MACHINA_DB for the test, restoring any prior value
// afterwards (t.Setenv cannot express "unset").
func unsetMACHINA_DB(t *testing.T) {
	t.Helper()
	old, wasSet := os.LookupEnv("MACHINA_DB")
	if err := os.Unsetenv("MACHINA_DB"); err != nil {
		t.Fatalf("unset MACHINA_DB: %v", err)
	}
	t.Cleanup(func() {
		if wasSet {
			os.Setenv("MACHINA_DB", old)
		}
	})
}

// pointConfigDirAtTempDir points the OS user config dir at a fresh temp dir
// for the duration of the test, so dbPath() resolution never touches the real
// per-user config location.
func pointConfigDirAtTempDir(t *testing.T) string {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		t.Skip("dbPath default location is not exercised on windows")
	case "darwin":
		// os.UserConfigDir derives Application Support from $HOME on darwin.
		t.Setenv("HOME", t.TempDir())
	default:
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("resolve user config dir: %v", err)
	}
	return dir
}

func TestDBPathEnvOverride(t *testing.T) {
	want := filepath.Join(t.TempDir(), "sub", "x.db")
	t.Setenv("MACHINA_DB", want)

	got, err := dbPath(t.TempDir())
	if err != nil {
		t.Fatalf("dbPath: %v", err)
	}
	if got != want {
		t.Errorf("dbPath = %q, want the MACHINA_DB value %q", got, want)
	}
	// The override is used verbatim: no parent directories are created.
	if _, err := os.Stat(filepath.Dir(want)); !os.IsNotExist(err) {
		t.Errorf("dbPath created the override's parent directory: %v", err)
	}
}

func TestDBPathDefault(t *testing.T) {
	unsetMACHINA_DB(t)
	configDir := pointConfigDirAtTempDir(t)

	got, err := dbPath(t.TempDir())
	if err != nil {
		t.Fatalf("dbPath: %v", err)
	}
	if want := filepath.Join("machina", "machina.db"); !strings.HasSuffix(got, want) {
		t.Errorf("dbPath = %q, want a path ending in %q under the config dir %q", got, want, configDir)
	}
	// dbPath creates the machina parent directory (the config dir itself may
	// not exist yet either).
	info, err := os.Stat(filepath.Dir(got))
	if err != nil || !info.IsDir() {
		t.Errorf("dbPath did not create its parent directory %q: %v", filepath.Dir(got), err)
	}
}

// seedLegacyDB builds a legacy next-to-executable database with one results
// row and one settings row, returning its directory.
func seedLegacyDB(t *testing.T) (dir, dbPath string) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "legacy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir legacy dir: %v", err)
	}
	dbPath = filepath.Join(dir, "machina.db")
	store, err := openStore(dbPath)
	if err != nil {
		t.Fatalf("openStore legacy: %v", err)
	}
	defer store.Close()
	if err := store.RecordResult(ExerciseResult{
		LessonID: "home-fj", CompletedAt: 1000, AccuracyPct: 100, WPM: 20,
		ErrorCount: 0, CorrectCount: 46, TotalCount: 46, ElapsedMs: 138000,
	}); err != nil {
		t.Fatalf("RecordResult: %v", err)
	}
	if err := store.SetSetting("page", "stats"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	return dir, dbPath
}

func TestOpenStoreMigratesLegacyDB(t *testing.T) {
	unsetMACHINA_DB(t)
	legacyDir, legacyDB := seedLegacyDB(t)
	configDir := pointConfigDirAtTempDir(t)

	store, err := openStoreAt(legacyDir)
	if err != nil {
		t.Fatalf("openStoreAt: %v", err)
	}
	defer store.Close()

	newDB := filepath.Join(configDir, "machina", "machina.db")
	if _, err := os.Stat(newDB); err != nil {
		t.Fatalf("migrated db missing at %q: %v", newDB, err)
	}
	if got := schemaVersion(t, newDB); got != "4" {
		t.Errorf("migrated schema_version = %q, want %q", got, "4")
	}

	// The seeded rows survived the copy.
	db, err := sql.Open("sqlite", newDB)
	if err != nil {
		t.Fatalf("open migrated db: %v", err)
	}
	defer db.Close()
	var results int
	if err := db.QueryRow(`SELECT COUNT(*) FROM results`).Scan(&results); err != nil {
		t.Fatalf("count migrated results: %v", err)
	}
	if results != 1 {
		t.Errorf("migrated results rows = %d, want 1", results)
	}
	var page string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key = 'page'`).Scan(&page); err != nil {
		t.Fatalf("read migrated setting: %v", err)
	}
	if page != "stats" {
		t.Errorf("migrated page setting = %q, want %q", page, "stats")
	}

	// Copy, not move: the legacy db stays in place as a backup.
	if _, err := os.Stat(legacyDB); err != nil {
		t.Errorf("legacy db no longer exists after migration: %v", err)
	}
}

// TestMigrateLegacyDBCopiesSidecars checks the copy step directly: the legacy
// db and any -wal/-shm sidecars ride along, the legacy files stay in place,
// and an existing new-location db is never overwritten (the migration runs at
// most once).
func TestMigrateLegacyDBCopiesSidecars(t *testing.T) {
	legacyDir := t.TempDir()
	legacyDB := filepath.Join(legacyDir, "machina.db")
	contents := map[string]string{"": "db", "-wal": "wal", "-shm": "shm"}
	for suffix, content := range contents {
		if err := os.WriteFile(legacyDB+suffix, []byte(content), 0o644); err != nil {
			t.Fatalf("write legacy%s: %v", suffix, err)
		}
	}
	newDir := t.TempDir()
	newDB := filepath.Join(newDir, "machina.db")

	if err := migrateLegacyDB(legacyDir, newDB); err != nil {
		t.Fatalf("migrateLegacyDB: %v", err)
	}
	for suffix, want := range contents {
		got, err := os.ReadFile(newDB + suffix)
		if err != nil {
			t.Fatalf("migrated%s missing: %v", suffix, err)
		}
		if string(got) != want {
			t.Errorf("migrated%s = %q, want %q", suffix, got, want)
		}
		if legacy, err := os.ReadFile(legacyDB + suffix); err != nil || string(legacy) != want {
			t.Errorf("legacy%s not intact after copy: %q, %v", suffix, legacy, err)
		}
	}

	// A second run must not clobber the new-location db.
	if err := os.WriteFile(newDB, []byte("edited"), 0o644); err != nil {
		t.Fatalf("edit migrated db: %v", err)
	}
	if err := migrateLegacyDB(legacyDir, newDB); err != nil {
		t.Fatalf("second migrateLegacyDB: %v", err)
	}
	if got, err := os.ReadFile(newDB); err != nil || string(got) != "edited" {
		t.Errorf("second migration overwrote the new db: %q, %v", got, err)
	}
}

func TestOpenStoreEnvOverrideSkipsMigration(t *testing.T) {
	legacyDir, legacyDB := seedLegacyDB(t)
	override := filepath.Join(t.TempDir(), "override.db")
	t.Setenv("MACHINA_DB", override)

	store, err := openStoreAt(legacyDir)
	if err != nil {
		t.Fatalf("openStoreAt: %v", err)
	}
	defer store.Close()

	// The override db is created fresh: the legacy db was not copied into it.
	if got := schemaVersion(t, override); got != "4" {
		t.Errorf("override schema_version = %q, want %q", got, "4")
	}
	db, err := sql.Open("sqlite", override)
	if err != nil {
		t.Fatalf("open override db: %v", err)
	}
	defer db.Close()
	var results int
	if err := db.QueryRow(`SELECT COUNT(*) FROM results`).Scan(&results); err != nil {
		t.Fatalf("count override results: %v", err)
	}
	if results != 0 {
		t.Errorf("override results rows = %d, want 0 (migration must be skipped)", results)
	}
	// The legacy db is untouched.
	if got := schemaVersion(t, legacyDB); got != "4" {
		t.Errorf("legacy schema_version = %q, want %q", got, "4")
	}
}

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
