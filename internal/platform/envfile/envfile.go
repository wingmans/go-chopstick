// Package envfile loads local development environment files.
package envfile

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Read parses a local environment file without modifying the process.
// A missing file contributes no values.
func Read(path string) (map[string]string, error) {
	values := make(map[string]string)

	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return values, nil
	}

	if err != nil {
		return nil, fmt.Errorf("open environment file: %w", err)
	}

	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name, value, found := strings.Cut(line, "=")

		name = strings.TrimSpace(strings.TrimPrefix(name, "export "))
		if !found || name == "" || strings.ContainsAny(name, " \t\x00") {
			return nil, fmt.Errorf("invalid environment entry in %s at line %d", path, lineNumber)
		}

		if _, exists := values[name]; exists {
			continue
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '\'' && value[len(value)-1] == '\'') ||
			(value[0] == '"' && value[len(value)-1] == '"')) {
			value = value[1 : len(value)-1]
		}

		values[name] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read environment file: %w", err)
	}

	return values, nil
}
