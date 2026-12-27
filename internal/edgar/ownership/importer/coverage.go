package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/edgar/sec"
)

// FamilyCoverage compares indexed accessions with raw files and current
// parser outcomes. Raw availability and processing are independent.
type FamilyCoverage struct {
	store.Coverage

	Cached int64
	Bytes  int64
}

type coverageByFamily map[string]*FamilyCoverage

func newCoverage() coverageByFamily {
	result := make(coverageByFamily)
	for _, family := range []string{ownership.FamilyInstitutional, ownership.FamilyBeneficial, ownership.FamilyInsider} {
		result[family] = &FamilyCoverage{
			Family: family, Version: ownership.ParserVersion, Status: "pending",
		}
	}

	return result
}

// count is called once per unique accession, including reused filings.
func (c coverageByFamily) count(ctx context.Context, db *store.Store, directory string, record sec.EdgarIndex, accession string) error {
	family, _ := ownership.Family(record.FormType)
	row := c[family]
	row.Expected++

	date := record.DateFiled.Format(time.DateOnly)
	if row.FromDate == "" || date < row.FromDate {
		row.FromDate = date
	}

	row.ThroughDate = max(row.ThroughDate, date)

	size, err := sec.RawFilingSize(directory, record.FilingPath)
	if err != nil {
		return err
	}

	if size > 0 {
		row.Cached++
		row.Bytes += size
	}

	state, err := db.Status(ctx, accession)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if state.ParserVersion == ownership.ParserVersion && state.FormType == ownership.NormalizeFormType(record.FormType) {
		switch state.Status {
		case "processed":
			row.Processed++
		case "unsupported":
			row.Unsupported++
		case "failed":
			row.Failed++
		}
	}

	row.Status = "partial"
	if row.Cached == row.Expected && row.Processed+row.Unsupported == row.Expected {
		row.Status = "complete"
	}

	return nil
}

func (c coverageByFamily) save(ctx context.Context, db *store.Store, cfg Config, started time.Time) error {
	now := time.Now().UTC()
	for _, row := range c {
		row.StartedAt, row.CompletedAt = started, now

		switch {
		case !cfg.FromDate.IsZero():
			row.FromDate = cfg.FromDate.Format(time.DateOnly)
		case cfg.FromYear != 0:
			row.FromDate = fmt.Sprintf("%04d-01-01", cfg.FromYear)
		default:
			row.FromDate = ""
		}

		row.ThroughDate = now.Format(time.DateOnly)
		if cfg.ToYear != 0 {
			row.ThroughDate = fmt.Sprintf("%04d-12-31", cfg.ToYear)
		}

		if err := db.SaveCoverage(ctx, row.Coverage); err != nil {
			return err
		}
	}

	return nil
}

// InspectCoverage reads local master and daily indexes by filing date.
// A zero start includes all available dates. No downloads or writes are made.
func InspectCoverage(ctx context.Context, db *store.Store, master, directory string, from, today time.Time) ([]FamilyCoverage, error) {
	counts := newCoverage()
	seen := make(map[string]struct{})
	visit := func(record sec.EdgarIndex) error {
		if record.DateFiled.Before(from) || record.DateFiled.After(today) || !ownership.SupportsForm(record.FormType) {
			return nil
		}

		id, err := ownership.AccessionFromPath(record.FilingPath)
		if err != nil {
			return err
		}

		if _, duplicate := seen[id]; duplicate {
			return nil
		}

		seen[id] = struct{}{}

		return counts.count(ctx, db, directory, record, id)
	}

	file, err := os.Open(master)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	reader := sec.NewIndexReader(file, sec.IndexFilter{FromDate: from})

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, err
		}

		if err := visit(record); err != nil {
			return nil, err
		}
	}

	paths, err := filepath.Glob(filepath.Join(filepath.Dir(master), "daily", "master.*.idx"))
	if err != nil {
		return nil, err
	}

	for _, path := range paths {
		if filepath.Base(path) < from.Format("master.20060102.idx") {
			continue
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		records, err := sec.ParseDailyIndex(ctx, raw)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		for _, record := range records {
			if err := visit(record); err != nil {
				return nil, err
			}
		}
	}

	return []FamilyCoverage{
		*counts[ownership.FamilyInstitutional],
		*counts[ownership.FamilyBeneficial],
		*counts[ownership.FamilyInsider],
	}, nil
}
