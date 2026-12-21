package edgar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/ingest/edgar/polling/store"
)

type weeklyReport struct {
	From    string   `json:"from"`
	Through string   `json:"through"`
	Added   []string `json:"added"`
	Changed []string `json:"possible_corrections"`
	Missing []string `json:"possible_removals"`
}

func (s indexSchedule) reconcileWeek(ctx context.Context, state indexProgress, friday time.Time) error {
	// Refresh every quarter spanned by a missed run. Compare the whole
	// monitored portion of each quarter so older corrections are visible.
	first := quarterStart(state.Start)
	if !state.WeeklyThrough.IsZero() {
		first = quarterStart(state.WeeklyThrough.AddDate(0, 0, 1))
	}

	from := first
	if from.Before(state.Start) {
		from = state.Start
	}

	report := weeklyReport{From: from.Format(time.DateOnly), Through: friday.Format(time.DateOnly)}

	catalog, err := s.store.IndexFilings(ctx, report.From, report.Through)
	if err != nil {
		return err
	}

	additions := make(map[string]events.Event)

	for q := first; !q.After(friday); q = q.AddDate(0, 3, 0) {
		path, err := sec.RefreshQuarter(ctx, s.client, s.config, q)
		if err != nil {
			return err
		}

		if err := s.compareQuarter(ctx, path, &report, catalog, additions); err != nil {
			return err
		}
	}

	for accession, filing := range catalog {
		if filing.FilingDate != "" {
			report.Missing = append(report.Missing, accession)
		}
	}

	slices.Sort(report.Missing)
	slices.Sort(report.Changed)

	// Never replace the historical master with a partial bootstrap.
	if err := s.stitchCompleteCache(ctx, friday); err != nil {
		return err
	}

	for batch := range slices.Chunk(slices.Collect(maps.Values(additions)), 1000) {
		added, err := polling.RecordDiscoveries(ctx, s.store, batch)
		if err != nil {
			return err
		}

		for _, event := range added {
			report.Added = append(report.Added, event.AccessionNumber)
		}
	}

	slices.Sort(report.Added)

	path := filepath.Join(s.dailyDir, "weekly-"+report.Through+".json")
	if err := writeIndexState(path, report); err != nil {
		return err
	}

	s.logger.Info("quarterly EDGAR index comparison", "report", path,
		"new", len(report.Added), "possible_corrections", len(report.Changed),
		"possible_removals", len(report.Missing))

	return nil
}

func (s indexSchedule) compareQuarter(ctx context.Context, path string, report *weeklyReport,
	catalog map[string]store.IndexFiling, additions map[string]events.Event,
) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	reader := sec.NewIndexReader(file, sec.IndexFilter{})

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		date := record.DateFiled.Format(time.DateOnly)
		if date < report.From || date > report.Through {
			continue
		}

		id := accessionFromPath(record.FilingPath)

		entry, known := catalog[id]
		if !known {
			if previous, ok := additions[id]; ok {
				if record.FilingPath < previous.FilingPath {
					additions[id] = scheduledIndexEvent(record)
				}

				continue
			}

			// Atom may have recorded the accession outside this date range.
			filing, err := s.store.GetFiling(ctx, id)
			if errors.Is(err, os.ErrNotExist) {
				additions[id] = scheduledIndexEvent(record)

				continue
			}

			if err != nil {
				return err
			}

			entry = store.IndexFiling{FilingDate: filing.FilingDate, FormType: filing.FormType}
		}

		// Keep matched keys to ignore subsequent CIK paths for this filing.
		if entry.FilingDate != "" && (entry.FilingDate != date || entry.FormType != record.FormType) {
			report.Changed = append(report.Changed, id)
		}

		catalog[id] = store.IndexFiling{}
	}
}

func (s indexSchedule) stitchCompleteCache(ctx context.Context, through time.Time) error {
	archives, err := sec.QuarterlyArchives(s.config.SinceYear, through, s.config.BaseURL)
	if err != nil {
		return err
	}

	for _, archive := range archives {
		if _, err := os.Stat(filepath.Join(s.config.Directory, archive.FileName)); errors.Is(err, os.ErrNotExist) {
			s.logger.Warn("skipping master stitch, missing quarter", "quarter", archive.FileName)

			return nil
		} else if err != nil {
			return err
		}
	}

	return sec.StitchToContext(ctx, s.config.Directory, s.config.MasterPath)
}
