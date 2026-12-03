package store

import (
	"context"
	"database/sql"
	_ "embed"

	"wingman.com/chopstick/internal/platform/sqlite"
)

const pollingSchemaVersion = 1

//go:embed sql/schema.sql
var pollingSchema string

// Initialize creates the polling schema during setup.
func Initialize(ctx context.Context, path string) (*sql.DB, error) {
	db, _, err := sqlite.Initialize(ctx, path, "polling", pollingSchemaVersion, pollingSchema)

	return db, err
}

// OpenExisting opens the provisioned polling database.
func OpenExisting(ctx context.Context, path string) (*sql.DB, error) {
	return sqlite.OpenExisting(ctx, path, pollingSchemaVersion)
}

// InspectSchema reads the polling schema version.
func InspectSchema(ctx context.Context, path string) error {
	return sqlite.InspectSchema(ctx, path, pollingSchemaVersion)
}
