package edgar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/platform/ctxlog"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

const (
	reconciliationProgressEvery = 5 * time.Second
	newsSeedDays                = 90
)

// DiscoveryConfig describes the retained indexes, filing cache and EDGAR scope.
type DiscoveryConfig struct {
	NATSURL           string
	PollingDB         string
	FilingsDirectory  string
	MasterPath        string
	IndexDirectory    string
	IndexZipDirectory string
	UserAgent         string
	BaseURL           string
	SetName           string
	CIKs              []string
	FormTypes         []string
	FromYear          int
	OwnershipFrom     time.Time // Zero leaves historical ownership discovery disabled.
}

// IndexStartYear covers both the financial scope and any requested ownership history.
func (config DiscoveryConfig) IndexStartYear() int {
	if config.OwnershipFrom.IsZero() {
		return config.FromYear
	}

	return min(config.FromYear, config.OwnershipFrom.Year())
}

func EnsureMasterIndex(ctx context.Context, client *http.Client,
	config DiscoveryConfig, logger *slog.Logger, requestGate *sec.RequestGate,
) error {
	if _, err := os.Stat(config.MasterPath); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect master index: %w", err)
	}

	since := config.IndexStartYear()
	logger.Info("starting missing master index bootstrap",
		"from_year", since, "path", config.MasterPath)

	err := sec.DownloadIndex(ctx, client, sec.Config{
		Directory:     config.IndexDirectory,
		ZipDirectory:  config.IndexZipDirectory,
		MasterPath:    config.MasterPath,
		SinceYear:     since,
		UserAgent:     config.UserAgent,
		RefreshLatest: false,
		Stitch:        true,
		BaseURL:       config.BaseURL,
		RequestGate:   requestGate,
	})
	if err != nil {
		return err
	}

	logger.Info("master index bootstrap complete", "path", config.MasterPath)

	return nil
}

func ReconcileMasterIndex(ctx context.Context, config DiscoveryConfig,
	logger *slog.Logger,
) error {
	bus, err := events.Connect(ctx, config.NATSURL)
	if err != nil {
		return err
	}
	defer func() { _ = bus.Close() }()

	store, err := pollingstore.OpenExisting(ctx, config.PollingDB)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	return discover(ctx, bus, store, config, logger, false, time.Now().UTC())
}

func Discover(ctx context.Context, bus *events.NATS, store *pollingstore.Store, config DiscoveryConfig,
	logger *slog.Logger,
) error {
	return discover(ctx, bus, store, config, logger, false, time.Time{})
}

// ReplayDiscoveries requeues the existing historical scope after a rebuild.
func ReplayDiscoveries(ctx context.Context, bus *events.NATS, store *pollingstore.Store, config DiscoveryConfig,
	logger *slog.Logger,
) error {
	return discover(ctx, bus, store, config, logger, true, time.Time{})
}

func discover(ctx context.Context, bus events.Publisher, store *pollingstore.Store, config DiscoveryConfig,
	logger *slog.Logger, replay bool, newsThrough time.Time,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)

	save := store.SaveDiscoveries
	if replay {
		save = store.ReplayDiscoveries
	}

	file, err := os.Open(config.MasterPath)
	if err != nil {
		return fmt.Errorf("open master index: %w", err)
	}
	defer func() { _ = file.Close() }()

	today := newsThrough.Truncate(24 * time.Hour)
	if today.IsZero() {
		today = time.Now().UTC().Truncate(24 * time.Hour)
	}

	ownershipFrom := config.OwnershipFrom
	ownershipThrough := today
	fromYear := config.IndexStartYear()

	var newsFrom time.Time

	if !newsThrough.IsZero() {
		newsFrom = today.AddDate(0, 0, 1-newsSeedDays)
		fromYear = min(fromYear, newsFrom.Year())

		// Master reconciliation runs first. Leave monitored days to the
		// schedule so accession deduplication cannot turn live work into history.
		eastern, err := time.LoadLocation("America/New_York")
		if err != nil {
			return err
		}

		through, _ := indexWindow(newsThrough.In(eastern))

		state, err := loadIndexProgress(filepath.Join(filepath.Dir(config.MasterPath), "daily", "state.json"), through)
		if err != nil {
			return err
		}

		ownershipThrough = state.Start.AddDate(0, 0, -1)
	}

	reader := sec.NewIndexReader(file, sec.IndexFilter{FromYear: fromYear})
	financialFilter := config.financialFilter()

	if !ownershipFrom.IsZero() && !ownershipFrom.After(ownershipThrough) {
		logger.Info("master index ownership history", "from", ownershipFrom.Format(time.DateOnly),
			"through", ownershipThrough.Format(time.DateOnly))
	}

	batch := make([]events.Event, 0, 1000)
	examined := 0
	selected := 0
	discovered := 0
	lastProgress := time.Now()
	reportProgress := func() {
		logger.Info("master index discovery progress",
			"examined", examined, "matched", selected, "new", discovered)

		lastProgress = time.Now()
	}
	flush := func() error {
		if len(batch) > 0 {
			newEvents, saveErr := save(ctx, batch)
			if saveErr != nil {
				return saveErr
			}

			discovered += len(newEvents)
			batch = batch[:0]
		}

		return polling.PublishPending(ctx, store, bus)
	}

	for {
		record, readErr := reader.Next()
		if errors.Is(readErr, io.EOF) {
			if err := flush(); err != nil {
				return err
			}

			logger.Info("master index reconciliation complete",
				"examined", examined, "matched", selected,
				"new", discovered)

			return nil
		}

		if readErr != nil {
			return fmt.Errorf("read master index: %w", readErr)
		}

		examined++

		if time.Since(lastProgress) >= reconciliationProgressEvery {
			reportProgress()
		}

		inDiscoveryScope := shouldDiscover(record, financialFilter, ownershipFrom, ownershipThrough)
		if !inDiscoveryScope && !matchesNewsSeed(record, newsFrom, newsThrough) {
			continue
		}

		batch = append(batch, indexEvent(record))
		selected++

		if len(batch) == cap(batch) {
			if err := flush(); err != nil {
				return err
			}
		}
	}
}

func matchesNewsSeed(record sec.EdgarIndex, from, through time.Time) bool {
	return !through.IsZero() && !record.DateFiled.Before(from) && !record.DateFiled.After(through) &&
		sec.NewsCandidateTopic(record.FormType) != ""
}
