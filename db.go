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

// OpenStore opens (creating if necessary) the SQLite database in the user
// config directory and ensures the schema is current.
func OpenStore() (*Store, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate executable: %w", err)
	}

	return openStoreAt(filepath.Dir(exe))
}

// dbPath resolves the database file path. The MACHINA_DB environment variable
// overrides the location verbatim (the demo pipeline and tests use it to keep
// runs off the real per-user database); otherwise the db lives in a machina
// subdirectory of the OS user config directory. The parent directory is
// created because neither it nor the config dir itself may exist yet.
func dbPath(exeDir string) (string, error) {
	if env := os.Getenv("MACHINA_DB"); env != "" {
		return env, nil
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	dir := filepath.Join(configDir, "machina")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create db directory: %w", err)
	}
	return filepath.Join(dir, "machina.db"), nil
}

// openStoreAt resolves the db location for an app whose executable sits in
// exeDir, copies a legacy next-to-executable db to the new location on first
// run, and opens the store.
func openStoreAt(exeDir string) (*Store, error) {
	path, err := dbPath(exeDir)
	if err != nil {
		return nil, err
	}
	// With MACHINA_DB set the path is used verbatim: never migrate, so the
	// demo pipeline and tests cannot touch the real config-dir db.
	if os.Getenv("MACHINA_DB") == "" {
		if err := migrateLegacyDB(exeDir, path); err != nil {
			return nil, err
		}
	}
	return openStore(path)
}

// migrateLegacyDB copies a legacy machina.db (plus -wal/-shm sidecars when
// present) from next to the executable to the new location, when the
// new-location db does not exist yet. Copy, not move: the original stays
// untouched as a backup. Runs at most once — once the new-location db exists
// it is never overwritten, so later edits are not clobbered by the legacy
// file.
func migrateLegacyDB(exeDir, newPath string) error {
	legacyPath := filepath.Join(exeDir, "machina.db")
	if legacyPath == newPath {
		return nil
	}
	if _, err := os.Stat(newPath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat db %s: %w", newPath, err)
	}
	if _, err := os.Stat(legacyPath); err != nil {
		if os.IsNotExist(err) {
			return nil // no legacy db, nothing to migrate
		}
		return fmt.Errorf("stat legacy db %s: %w", legacyPath, err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		src := legacyPath + suffix
		if _, err := os.Stat(src); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("stat legacy db %s: %w", src, err)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("read legacy db %s: %w", src, err)
		}
		if err := os.WriteFile(newPath+suffix, data, 0o644); err != nil {
			return fmt.Errorf("write migrated db %s: %w", newPath+suffix, err)
		}
	}
	return nil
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
