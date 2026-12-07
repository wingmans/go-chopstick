package forex

import (
	"context"

	"wingmans/chopstick/internal/ingest/forex/internal/store"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"
)

// Setup initializes the forex database without contacting ECB.
func Setup(ctx context.Context, path string) error {
	if err := store.Initialize(ctx, path); err != nil {
		return databaseError(path, err)
	}

	return nil
}

// InspectSchema checks that the forex database can be opened for chart reads.
func InspectSchema(ctx context.Context, path string) error {
	db, err := store.OpenReadOnly(ctx, path)
	if err != nil {
		return databaseError(path, err)
	}

	return db.Close()
}

func databaseError(path string, err error) error {
	command := "./bin/chop setup --forex"
	if path != appdata.Path("forex.db") {
		command += " --database " + xerr.ShellArg(path)
	}

	return sqlite.SetupError(err, "Forex", path, command)
}
