// Package appdata owns application data paths and file locking helpers.
package appdata

import (
	"path/filepath"
	"strings"
)

const (
	// EnvName configures the directory containing all application data.
	EnvName = "CHOP_DATA_DIR"

	// DefaultRoot is the project-local application data directory.
	DefaultRoot = "data"
)

// Dir is the application data directory selected at startup.
type Dir string

// Root returns the cleaned directory, defaulting to project-local storage.
func (dir Dir) Root() string {
	root := strings.TrimSpace(string(dir))
	if root == "" {
		return DefaultRoot
	}

	return filepath.Clean(root)
}

// Path returns a path below this data directory.
func (dir Dir) Path(elements ...string) string {
	return filepath.Join(append([]string{dir.Root()}, elements...)...)
}
