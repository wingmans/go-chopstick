package register

import (
	"context"
	"fmt"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/platform/sqlite"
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
