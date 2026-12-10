package store

import (
	_ "embed"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"
)

const schemaVersion = 1

//go:embed sql/schema.sql
var schemaSQL string

// SetupError adds the setup command for this database to an open failure.
func SetupError(path string, err error) error {
	command := "./bin/chop setup --ownership"
	if path != appdata.Path("ownership.db") {
		command += " --ownership-db " + xerr.ShellArg(path)
	}

	return sqlite.SetupError(err, "Ownership", path, command)
}

//go:embed sql/session.sql
var sessionSchema string
