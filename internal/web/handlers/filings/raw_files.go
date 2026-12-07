package filings

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"wingman.com/chopstick/internal/edgar/parser"
)

type rawFiles struct {
	parsedDir  string
	filingsDir string
}

func newRawFiles(parsedDir string) rawFiles {
	return rawFiles{
		parsedDir:  parsedDir,
		filingsDir: filepath.Join(filepath.Dir(parsedDir), "cache", "filings"),
	}
}

// loadParsedFiling reads one raw parsed filing.json artifact.
func (s rawFiles) loadParsedFiling(
	ctx context.Context,
	cik string,
	accession string,
) (*parser.ParsedFiling, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	cik, accession, err := normalizeFilingKey(cik, accession)
	if err != nil {
		return nil, os.ErrNotExist
	}

	path := filepath.Join(s.parsedDir, cik, accession, "filing.json")
	if !withinDirectory(s.parsedDir, path) {
		return nil, os.ErrNotExist
	}

	filing, err := parser.LoadParsedFiling(path)

	return filing, err
}

// resolveSourcePath resolves the original filing source path for parsed document bytes.
func (s rawFiles) resolveSourcePath(ctx context.Context, filing *parser.ParsedFiling) (string, error) {
	if err := checkContext(ctx); err != nil {
		return "", err
	}

	var source string

	switch filing.SourceBase {
	case "absolute":
		source = filing.SourcePath
	case "filings":
		source = filepath.Join(s.filingsDir,
			filepath.FromSlash(filing.SourcePath))
	default:
		return "", os.ErrNotExist
	}

	root := filepath.Dir(s.parsedDir)

	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", os.ErrNotExist
	}

	resolvedSource, err := filepath.EvalSymlinks(source)
	if err != nil || !withinDirectory(resolvedRoot, resolvedSource) {
		return "", os.ErrNotExist
	}

	return resolvedSource, nil
}

func normalizeFilingKey(cik, accession string) (string, string, error) {
	cik = canonicalCIK(cik)

	accession = strings.TrimSpace(accession)
	if cik == "" || accession == "" || accession == "." || accession == ".." || strings.ContainsAny(accession, "/\\") {
		return "", "", os.ErrNotExist
	}

	return cik, accession, nil
}

func checkContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

// withinDirectory checks if the given path is within the specified directory.
// This is to eliminate security warnings related to path traversal attacks.
func withinDirectory(directory, path string) bool {
	directory, err := filepath.Abs(directory)
	if err != nil {
		return false
	}

	path, err = filepath.Abs(path)
	if err != nil {
		return false
	}

	relative, err := filepath.Rel(directory, path)

	return err == nil && relative != ".." &&
		!strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
