package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite"
)

// Store wraps the application's SQLite database.
type Store struct {
	db *sql.DB
}

// OpenStore opens (creating if necessary) the SQLite database at machina.db,
// located next to the executable, and ensures the schema is current.
func OpenStore() (*Store, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate executable: %w", err)
	}

	return openStore(filepath.Join(filepath.Dir(exe), "machina.db"))
}

// openStore opens (creating if necessary) the SQLite database at dbPath and
// ensures the schema is current. Split from OpenStore so tests can use a
// temp-dir path.
func openStore(dbPath string) (*Store, error) {
	// busy_timeout makes concurrent writers queue instead of failing with
	// SQLITE_BUSY: the frontend fires several binding calls concurrently (e.g.
	// the page and lesson_id settings writes), and a silently dropped write
	// would lose UI state.
	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS meta (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`); err != nil {
		db.Close()
		return nil, fmt.Errorf("create meta table: %w", err)
	}

	if _, err := db.Exec(`INSERT OR IGNORE INTO meta (key, value) VALUES ('schema_version', '1')`); err != nil {
		db.Close()
		return nil, fmt.Errorf("seed schema version: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

// migrate brings the schema up to the current version, branching from the
// stored schema_version.
func migrate(db *sql.DB) error {
	var value string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&value); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	version, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("parse schema version %q: %w", value, err)
	}

	if version < 2 {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS results (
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
			return fmt.Errorf("create results table: %w", err)
		}
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_results_lesson ON results (lesson_id)`); err != nil {
			return fmt.Errorf("create results index: %w", err)
		}
		if _, err := db.Exec(`UPDATE meta SET value = '2' WHERE key = 'schema_version'`); err != nil {
			return fmt.Errorf("bump schema version: %w", err)
		}
	}

	if version < 3 {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`); err != nil {
			return fmt.Errorf("create settings table: %w", err)
		}
		if _, err := db.Exec(`UPDATE meta SET value = '3' WHERE key = 'schema_version'`); err != nil {
			return fmt.Errorf("bump schema version: %w", err)
		}
	}

	if version < 4 {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS custom_lessons (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			text TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`); err != nil {
			return fmt.Errorf("create custom_lessons table: %w", err)
		}
		if _, err := db.Exec(`UPDATE meta SET value = '4' WHERE key = 'schema_version'`); err != nil {
			return fmt.Errorf("bump schema version: %w", err)
		}
	}

	return nil
}

// Close closes the underlying database.
func (s *Store) Close() error {
	return s.db.Close()
}
