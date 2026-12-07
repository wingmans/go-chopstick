package register

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/register/dbgen"
)

// Register contains the paths shared by the operator and viewer.
type Register struct {
	Database string
	raw      string
}

// At returns a Register rooted at the given directory.
// The database will be located at <root>/register.db and raw batch files at <root>/register/raw.
func At(root string) Register {
	return Register{
		Database: filepath.Join(root, "register.db"),
		raw:      filepath.Join(root, "register", "raw"),
	}
}

func (r Register) Setup(ctx context.Context) error {
	lock, err := appdata.AcquireLock(r.lockPath())
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()

	for _, state := range []string{pending, accepted, rejected} {
		if err := os.MkdirAll(filepath.Join(r.raw, state), 0o750); err != nil {
			return err
		}
	}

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

func (r Register) lockPath() string {
	return filepath.Join(filepath.Dir(r.raw), "register.lock")
}

func (r Register) withWriteLock(ctx context.Context, run func(*sql.DB, []batchFile) error) error {
	if _, err := os.Stat(r.Database); err != nil {
		return setupError(err)
	}

	lock, err := appdata.AcquireLock(r.lockPath())
	if err != nil {
		return fmt.Errorf("register writer: %w", err)
	}

	defer func() { _ = lock.Close() }()

	db, err := sqlite.OpenExisting(ctx, r.Database, schemaVersion)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	files, err := r.files()
	if err != nil {
		return err
	}

	return run(db, files)
}

func setupError(err error) error {
	if sqlite.NeedsSetup(err) {
		return fmt.Errorf("register requires chop setup --register: %w", err)
	}

	return err
}
