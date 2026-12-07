package edgar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	appconfig "wingman.com/chopstick/internal/config"

	"wingman.com/chopstick/internal/edgar/sec"
)

// IndexCoverage reports raw filing availability for the current quarter.
type IndexCoverage struct {
	Quarter       string
	QuarterCached bool
	MasterState   string
	LatestFiling  time.Time
	Indexed       int
	Downloaded    int
	Filings       []IndexedFiling
}

// IndexedFiling records whether the raw file for an index entry is present.
type IndexedFiling struct {
	sec.EdgarIndex

	Downloaded bool
}

// InspectIndexCoverage compares the master index with the local filing cache
// using the same filing selection as startup reconciliation.
func InspectIndexCoverage(ctx context.Context, config appconfig.Config, now time.Time, includeFilings bool) (IndexCoverage, error) {
	if config.SetName == "" || len(config.CIKs) == 0 {
		return IndexCoverage{}, errors.New("EDGAR_SET must select a nonempty constituent set")
	}

	inventory, err := InspectIndex(config.IndexDirectory, config.MasterPath)
	if err != nil {
		return IndexCoverage{}, fmt.Errorf("inspect index cache %s: %w", config.IndexDirectory, err)
	}

	file, err := os.Open(config.MasterPath)
	if err != nil {
		return IndexCoverage{}, fmt.Errorf("open master index: %w", err)
	}
	defer func() { _ = file.Close() }()

	root, err := os.Stat(config.FilingsDirectory)
	if err != nil {
		return IndexCoverage{}, fmt.Errorf("inspect filing cache: %w", err)
	}

	if !root.IsDir() {
		return IndexCoverage{}, fmt.Errorf("filing cache %s is not a directory", config.FilingsDirectory)
	}

	quarter := (int(now.Month())-1)/3 + 1
	start := time.Date(now.Year(), time.Month(3*quarter-2), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 3, 0)
	result := IndexCoverage{
		Quarter: fmt.Sprintf("%d-QTR%d", now.Year(), quarter), MasterState: inventory.MasterState,
	}
	result.QuarterCached = slices.Contains(inventory.AvailablePeriods, result.Quarter)
	reader := sec.NewIndexReader(file, sec.IndexFilter{})
	filter := sec.IndexFilter{CIKs: config.CIKs, FormTypes: config.FormTypes}
	seen := make(map[string]struct{})

	for {
		if err := ctx.Err(); err != nil {
			return IndexCoverage{}, err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return result, nil
		}

		if err != nil {
			return IndexCoverage{}, fmt.Errorf("read master index %s: %w", config.MasterPath, err)
		}

		if record.DateFiled.After(result.LatestFiling) {
			result.LatestFiling = record.DateFiled
		}

		if record.DateFiled.Before(start) || !record.DateFiled.Before(end) || !shouldDiscover(record, filter) {
			continue
		}

		accessionFile := filepath.Base(record.FilingPath)
		if _, duplicate := seen[accessionFile]; duplicate {
			continue
		}

		seen[accessionFile] = struct{}{}

		present, err := rawFilingPresent(config.FilingsDirectory, record.FilingPath)
		if err != nil {
			return IndexCoverage{}, err
		}

		result.Indexed++
		if present {
			result.Downloaded++
		}

		if includeFilings {
			result.Filings = append(result.Filings, IndexedFiling{EdgarIndex: record, Downloaded: present})
		}
	}
}

func rawFilingPresent(directory, filingPath string) (bool, error) {
	path, err := sec.LocalFilingPath(directory, filingPath)
	if err != nil {
		return false, err
	}

	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("inspect raw filing: %w", err)
	}

	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("raw filing %s is not a regular file", path)
	}

	return info.Size() > 0, nil
}
