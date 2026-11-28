package store

import (
	_ "embed"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/platform/xerr"
)

const analysisSchemaVersion = 3

//go:embed sql/schema.sql
var analysisSchema string

// SetupError adds the setup command for this database to an open failure.
func SetupError(path string, err error) error {
	command := "./bin/chop setup"
	if path != appdata.Path("analysis.db") {
		command += " --analysis-db " + xerr.ShellArg(path)
	}

	return sqlite.SetupError(err, "Analysis", path, command)
}
