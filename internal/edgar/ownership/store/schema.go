package store

import (
	_ "embed"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/platform/xerr"
)

const schemaVersion = 2

//go:embed sql/schema.sql
var schemaSQL string

// SetupError adds the setup command for this database to an open failure.
func SetupError(path string, err error) error {
	command := "./bin/chop setup"
	if path != appdata.Path("ownership.db") {
		command += " --ownership-db " + xerr.ShellArg(path)
	}

	return sqlite.SetupError(err, "Ownership", path, command)
}

//go:embed sql/session.sql
var sessionSchema string
