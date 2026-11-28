package store

import (
	"context"
	"database/sql"
	_ "embed"

	"wingman.com/chopstick/internal/platform/sqlite"
)

const mirrorSchemaVersion = 1

//go:embed sql/schema.sql
var mirrorSchema string

// Initialize creates the database used by an explicit catalog rebuild.
func Initialize(ctx context.Context, path string) (*sql.DB, bool, error) {
	return sqlite.Initialize(ctx, path, "mirror", mirrorSchemaVersion, mirrorSchema)
}

// OpenExisting opens the provisioned mirror catalog.
func OpenExisting(ctx context.Context, path string) (*sql.DB, error) {
	return sqlite.OpenExisting(ctx, path, mirrorSchemaVersion)
}
