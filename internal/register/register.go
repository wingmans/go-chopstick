package register

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

// Register contains the paths shared by the operator and viewer.
type Register struct {
	Database string
}

// At returns a Register rooted at the given directory.
func At(root string) Register {
	return Register{Database: filepath.Join(root, "register.db")}
}

func (r Register) Setup(ctx context.Context) error {
	db, _, err := sqlite.Initialize(ctx, r.Database, "register", schemaVersion, schema)
	if err != nil {
		return err
	}

	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return fmt.Errorf("prepare register queries: %w", err)
	}

	return errors.Join(queries.Close(), db.Close())
}

// InspectSchema checks that the register database can be opened for reads.
func (r Register) InspectSchema(ctx context.Context) error {
	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return sqlite.SetupError(err, "Register", r.Database, "./bin/chop setup --register")
	}

	return db.Close()
}

func timestamp() string {
	return time.Now().UTC().Format(sqlite.TimestampLayout)
}

func setupError(err error) error {
	if sqlite.NeedsSetup(err) {
		return fmt.Errorf("register requires chop setup --register: %w", err)
	}

	return err
}
