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
