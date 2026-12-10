package store

import (
	_ "embed"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"
)

const analysisSchemaVersion = 1

//go:embed sql/schema.sql
var analysisSchema string

// SetupError adds the setup command for this database to an open failure.
func SetupError(path string, err error) error {
	command := "./bin/chop setup --analysis"
	if path != appdata.Path("analysis.db") {
		command += " --analysis-db " + xerr.ShellArg(path)
	}

	return sqlite.SetupError(err, "Analysis", path, command)
}
