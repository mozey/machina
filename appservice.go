package main

// AppService exposes application state to the frontend.
type AppService struct {
	store *Store
}

// SchemaVersion returns the stored schema version string.
func (a *AppService) SchemaVersion() (string, error) {
	var value string
	err := a.store.db.QueryRow(
		`SELECT value FROM meta WHERE key = 'schema_version'`,
	).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}

// RecordResult persists one completed exercise run.
func (a *AppService) RecordResult(r ExerciseResult) error {
	return a.store.RecordResult(r)
}

// BestResults returns the best (highest-WPM) result per lesson.
func (a *AppService) BestResults() ([]LessonBest, error) {
	return a.store.BestResults()
}

// RecentResults returns up to limit results, most recent first.
func (a *AppService) RecentResults(limit int) ([]ExerciseResult, error) {
	return a.store.RecentResults(limit)
}

// GetSettings returns all stored settings as a key/value map.
func (a *AppService) GetSettings() (map[string]string, error) {
	return a.store.Settings()
}

// SetSetting upserts one setting key/value pair.
func (a *AppService) SetSetting(key, value string) error {
	return a.store.SetSetting(key, value)
}
