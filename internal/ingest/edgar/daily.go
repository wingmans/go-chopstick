package edgar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/ingest/edgar/polling/store"
)

type indexSchedule struct {
	client   *http.Client
	store    *store.Store
	config   sec.Config
	dailyDir string
	logger   *slog.Logger
}

type indexProgress struct {
	Start         time.Time `json:"start"`
	Through       time.Time `json:"through"`
	WeeklyThrough time.Time `json:"weekly_through"`
}

// RunIndexSchedule catches up on startup and each morning. The Atom worker
// drains the shared outbox even when there are no new Atom entries.
func RunIndexSchedule(ctx context.Context, client *http.Client, cfg DiscoveryConfig,
	db *store.Store, gate *sec.RequestGate, logger *slog.Logger,
) {
	eastern, err := time.LoadLocation("America/New_York")
	if err != nil {
		logger.Error("load EDGAR time zone", "error", err)

		return
	}

	schedule := indexSchedule{
		client: client, store: db, logger: logger,
		dailyDir: filepath.Join(filepath.Dir(cfg.MasterPath), "daily"),
		config: sec.Config{
			Directory: cfg.IndexDirectory, ZipDirectory: cfg.IndexZipDirectory,
			MasterPath: cfg.MasterPath, SinceYear: cfg.FromYear,
			UserAgent: cfg.UserAgent, BaseURL: cfg.BaseURL, RequestGate: gate,
		},
	}

	for ctx.Err() == nil {
		through, next := indexWindow(time.Now().In(eastern))
		if err := schedule.sync(ctx, through); err != nil && ctx.Err() == nil {
			logger.Warn("EDGAR index catch-up incomplete", "error", err)

			if retry := time.Now().Add(time.Hour); retry.Before(next) {
				next = retry
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}

// Use Eastern wall time for scheduling and UTC date-only values for SEC rows.
func indexWindow(now time.Time) (time.Time, time.Time) {
	morning := time.Date(now.Year(), now.Month(), now.Day(), 6, 0, 0, 0, now.Location())
	if now.Before(morning) {
		morning = morning.AddDate(0, 0, -1)
	}

	through := time.Date(morning.Year(), morning.Month(), morning.Day()-1, 0, 0, 0, 0, time.UTC)

	return through, morning.AddDate(0, 0, 1)
}

func loadIndexProgress(path string, through time.Time) (indexProgress, error) {
	var state indexProgress

	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		state.Start = through.AddDate(0, 0, -6)
	case err != nil:
		return state, err
	default:
		if err := json.Unmarshal(raw, &state); err != nil {
			return state, err
		}

		if state.Start.IsZero() {
			return state, errors.New("missing daily index start date")
		}
	}

	return state, nil
}

func (s indexSchedule) sync(ctx context.Context, through time.Time) error {
	path := filepath.Join(s.dailyDir, "state.json")

	state, err := loadIndexProgress(path, through)
	if err != nil {
		return err
	}

	// Pin the initial window even if the first request fails.
	if state.Through.IsZero() {
		if err := writeIndexState(path, state); err != nil {
			return err
		}
	}

	// Keep the two checkpoints independent. An unavailable daily file
	// should not stop a quarterly archive from filling the same gap.
	var dailyErr error
	if through.After(state.Through) {
		dailyErr = s.catchUp(ctx, state, through)
		if dailyErr == nil {
			state.Through = through
			if err := writeIndexState(path, state); err != nil {
				return err
			}
		}
	}

	daysSinceFriday := (through.Weekday() - time.Friday + 7) % 7

	friday := through.AddDate(0, 0, -int(daysSinceFriday))
	if friday.Before(state.Start) || !friday.After(state.WeeklyThrough) {
		return dailyErr
	}

	if err := s.reconcileWeek(ctx, state, friday); err != nil {
		return errors.Join(dailyErr, err)
	}

	state.WeeklyThrough = friday

	return errors.Join(dailyErr, writeIndexState(path, state))
}

func quarterStart(date time.Time) time.Time {
	return time.Date(date.Year(), (date.Month()-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC)
}

func (s indexSchedule) catchUp(ctx context.Context, state indexProgress, through time.Time) error {
	// Recheck the directory for late publications, including across rollover.
	from := state.Through.AddDate(0, 0, -6)
	if from.Before(state.Start) {
		from = state.Start
	}

	cfg := s.config
	cfg.Directory = s.dailyDir

	var failed error

	for q := quarterStart(from); !q.After(through); q = q.AddDate(0, 3, 0) {
		days, err := sec.DailyPublications(ctx, s.client, cfg, q)
		if err != nil {
			failed = errors.Join(failed, err)

			continue
		}

		for _, day := range days {
			if day.Before(state.Start) || day.After(through) {
				continue
			}

			if err := s.importDay(ctx, cfg, day); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}

				failed = errors.Join(failed, fmt.Errorf("%s: %w", day.Format(time.DateOnly), err))
			}
		}
	}

	return failed
}

type coverageCounts struct {
	Indexed    int `json:"indexed"`
	Atom       int `json:"atom"`
	KnownBatch int `json:"known_batch"`
	New        int `json:"new"`
}

type dayCoverage struct {
	All       coverageCounts `json:"all"`
	Ownership coverageCounts `json:"ownership"`
}

func (c *coverageCounts) add(source string) {
	c.Indexed++

	switch source {
	case "ATOM":
		c.Atom++
	case "BATCH":
		c.KnownBatch++
	default:
		c.New++
	}
}

// Scheduled catch-up is live work even when the SEC publishes a filing late.
// Keep BATCH as the first source for Atom coverage and path reconciliation.
func scheduledIndexEvent(record sec.EdgarIndex) events.Event {
	event := indexEvent(record)
	event.SelectionMode = "scheduled"

	return event
}

func (s indexSchedule) importDay(ctx context.Context, cfg sec.Config, day time.Time) error {
	publication := day.Format(time.DateOnly)

	receipt := filepath.Join(s.dailyDir, publication+".json")
	if _, err := os.Stat(receipt); !errors.Is(err, os.ErrNotExist) {
		return err
	}

	records, err := sec.DailyIndex(ctx, s.client, cfg, day)
	if err != nil {
		return err
	}

	// A multi-filer submission can have several CIK paths for one accession.
	seen := make(map[string]int)

	batch := make([]events.Event, 0, len(records))
	for _, record := range records {
		event := scheduledIndexEvent(record)
		if i, ok := seen[event.AccessionNumber]; ok {
			if event.FilingPath < batch[i].FilingPath {
				batch[i] = event
			}

			continue
		}

		seen[event.AccessionNumber] = len(batch)
		batch = append(batch, event)
	}

	// Use the transaction's actual inserts and the retained first source to
	// include Atom arrivals during catch-up, regardless of the Atom date.
	added, err := polling.RecordDiscoveries(ctx, s.store, batch)
	if err != nil {
		return err
	}

	for _, event := range added {
		delete(seen, event.AccessionNumber)
	}

	byDate := make(map[string]dayCoverage)

	for _, event := range batch {
		var source string

		if _, known := seen[event.AccessionNumber]; known {
			source, err = s.store.MatchDailyFiling(ctx, event.AccessionNumber, event.FilingDate)
			if err != nil {
				return err
			}
		}

		counts := byDate[event.FilingDate]
		counts.All.add(source)

		if ownership.SupportsForm(event.FormType) {
			counts.Ownership.add(source)
		}

		byDate[event.FilingDate] = counts
	}

	if err := writeIndexState(receipt, byDate); err != nil {
		return err
	}

	for date, counts := range byDate {
		s.logger.Info("daily EDGAR index coverage", "publication", publication,
			"filing_date", date, "all", counts.All, "ownership", counts.Ownership)
	}

	return nil
}
