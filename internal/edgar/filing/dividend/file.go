package dividend

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Save writes one already-built company dividend view without discovering any
// other files.
func Save(parsedDir string, view View) (string, error) {
	if strings.TrimSpace(parsedDir) == "" || strings.TrimSpace(view.CIK) == "" {
		return "", errors.New("dividend view requires a parsed directory and CIK")
	}

	root := filepath.Join(parsedDir, canonicalCIK(view.CIK))

	path := filepath.Join(root, "dividend-view.json")
	if err := os.MkdirAll(root, 0o750); err != nil {
		return "", fmt.Errorf("create dividend directory: %w", err)
	}

	file, err := os.CreateTemp(root, ".dividend-view-*.part")
	if err != nil {
		return "", fmt.Errorf("create dividend view: %w", err)
	}

	temporary := file.Name()
	defer func() { _ = file.Close(); _ = os.Remove(temporary) }()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(view); err != nil {
		return "", fmt.Errorf("encode dividend view: %w", err)
	}

	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close dividend view: %w", err)
	}

	if err := os.Rename(temporary, path); err != nil {
		return "", fmt.Errorf("store dividend view: %w", err)
	}

	return path, nil
}

func Load(path string) (View, error) {
	file, err := os.Open(path)
	if err != nil {
		return View{}, err
	}
	defer func() { _ = file.Close() }()

	var view View
	if err := json.NewDecoder(file).Decode(&view); err != nil {
		return View{}, fmt.Errorf("decode dividend view: %w", err)
	}

	if view.SchemaVersion != SchemaVersion {
		return View{}, fmt.Errorf("unsupported dividend view schema %d", view.SchemaVersion)
	}

	return view, nil
}
