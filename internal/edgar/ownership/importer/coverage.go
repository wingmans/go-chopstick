package importer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/ctxlog"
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

// The stitched master preserves the SEC's row order. Compare all forms,
// including days without a 13F, without keeping millions of rows in memory.
type indexWindow struct {
	first, last time.Time
	quarters    map[time.Time]hash.Hash
}

func quarterStart(date time.Time) time.Time {
	return time.Date(date.Year(), (date.Month()-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC)
}

func (w *indexWindow) add(record sec.EdgarIndex) {
	if w.quarters == nil {
		w.quarters = make(map[time.Time]hash.Hash)
	}

	if w.first.IsZero() || record.DateFiled.Before(w.first) {
		w.first = record.DateFiled
	}

	if record.DateFiled.After(w.last) {
		w.last = record.DateFiled
	}

	q := quarterStart(record.DateFiled)
	if w.quarters[q] == nil {
		w.quarters[q] = sha256.New()
	}

	hashIndexRow(w.quarters[q], record)
}

func hashIndexRow(h hash.Hash, record sec.EdgarIndex) {
	fmt.Fprintln(h, record.DateFiled.Format(time.DateOnly), record.FormType, record.FilingPath)
}

// A filing date alone cannot prove a publication window. Require matching
// archives and a complete SEC header for every intervening quarter.
func (w *indexWindow) verify(ctx context.Context, cfg Config) (time.Time, time.Time, error) {
	from := quarterStart(w.first)
	if cfg.FromDate.After(from) {
		from = cfg.FromDate
	}

	var through time.Time

	for q := quarterStart(w.first); !q.After(w.last); q = q.AddDate(0, 3, 0) {
		name := fmt.Sprintf("%d-QTR%d.zip", q.Year(), (q.Month()-1)/3+1)
		path := filepath.Join(filepath.Dir(cfg.MasterPath), "..", "index-zips", name)
		h := sha256.New()

		date, err := sec.ReadQuarterIndex(ctx, path, func(record sec.EdgarIndex, _ string) error {
			if !record.DateFiled.Before(from) {
				hashIndexRow(h, record)
			}

			return nil
		})
		if err != nil {
			return time.Time{}, time.Time{}, err
		}

		end := q.AddDate(0, 3, -1)
		if date.Before(q) || date.After(end) || (end.Before(w.last) && date.Before(end)) {
			return time.Time{}, time.Time{}, fmt.Errorf("incomplete date range in %s", name)
		}

		if w.quarters[q] == nil || !bytes.Equal(w.quarters[q].Sum(nil), h.Sum(nil)) {
			return time.Time{}, time.Time{}, fmt.Errorf("master index differs from %s", name)
		}

		through = date
	}

	if through.Before(w.last) || through.After(time.Now().UTC()) {
		return time.Time{}, time.Time{}, errors.New("invalid master index cutoff")
	}

	return from, through, nil
}

func (c coverageByFamily) save(ctx context.Context, db *store.Store, cfg Config, started time.Time, window indexWindow) error {
	institutional := c[ownership.FamilyInstitutional]
	if institutional.Status == "complete" {
		from, through, err := window.verify(ctx, cfg)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			ctxlog.FromContext(ctx).Warn("13F index coverage unverified", "error", err)

			institutional.Status = "partial"
		} else {
			window.first, window.last = from, through
		}
	}

	now := time.Now().UTC()
	for _, row := range c {
		row.StartedAt, row.CompletedAt = started, now
		if !window.first.IsZero() {
			row.FromDate = window.first.Format(time.DateOnly)
			row.ThroughDate = window.last.Format(time.DateOnly)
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
