package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/ingest/edgar"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/platform/ctxlog"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"

	"github.com/nats-io/nats.go"
)

type adminHandler struct {
	config      Config
	startedAt   time.Time
	logger      *slog.Logger
	mu          sync.Mutex
	active      *daemon.IndexImportStatus
	lastPreview *daemon.IndexImportStatus
	importer    func(context.Context, edgar.Config, *slog.Logger) error
	imports     sync.WaitGroup
}

// Handle decodes one local CLI command and delegates it to application logic.
func (h *adminHandler) Handle(ctx context.Context, payload []byte) []byte {
	var request daemon.Request
	if err := json.Unmarshal(payload, &request); err != nil {
		return encodeCommandResponse(daemon.Response{},
			fmt.Errorf("decode command: %w", err))
	}

	response := daemon.Response{}

	var err error

	switch request.Command {
	case daemon.CommandStatus:
		var status daemon.Status

		status, err = h.status(ctx)
		response.Status = &status
	case daemon.CommandListFailures:
		response.Failures, err = h.listFailures(ctx, request)
	case daemon.CommandRetryFailures:
		response.Retried, err = h.retryFailures(ctx, request.Stage)
	case daemon.CommandImportIndex:
		var accepted bool

		accepted, err = h.startIndexImport(ctx, request.IndexImport)
		response.IndexImport = &daemon.IndexImportResponse{
			Accepted: accepted,
		}
	case daemon.CommandIndexStatus:
		response.IndexStatus, err = h.indexStatus()
	case daemon.CommandDownload:
		err = h.requestDownload(ctx, request.Accession)
	default:
		err = fmt.Errorf("unknown command %q", request.Command)
	}

	return encodeCommandResponse(response, err)
}

func (h *adminHandler) indexStatus() (*daemon.IndexStatusResponse, error) {
	inventory, err := edgar.InspectIndex(
		h.config.IndexDirectory, h.config.MasterPath,
	)
	if err != nil {
		return nil, err
	}

	result := &daemon.IndexStatusResponse{
		Directory: inventory.Directory, MasterPath: inventory.MasterPath,
		MasterState:      inventory.MasterState,
		AvailablePeriods: inventory.AvailablePeriods,
		MissingPeriods:   inventory.MissingPeriods,
		ImportedPeriods:  inventory.ImportedPeriods,
		ActiveImport:     h.activeIndexImport(), LastPreview: h.lastIndexPreview(),
	}

	if inventory.LastImport != nil {
		result.LastImport = &daemon.IndexImportSummary{
			CommittedAt: inventory.LastImport.CommittedAt,
			Files:       inventory.LastImport.Files,
			Periods:     inventory.LastImport.Periods,
			Examined:    inventory.LastImport.Examined,
			Queued:      inventory.LastImport.Queued,
			Duplicates:  inventory.LastImport.Duplicates,
		}
	}

	return result, nil
}

func encodeCommandResponse(response daemon.Response, responseErr error) []byte {
	if responseErr != nil {
		response.Error = responseErr.Error()
	}

	payload, err := json.Marshal(response)
	if err != nil {
		return []byte(`{"error":"encode command response"}`)
	}

	return payload
}

func (h *adminHandler) status(ctx context.Context) (daemon.Status, error) {
	store, err := pollingstore.OpenExisting(ctx, h.config.PollingDB)
	if err != nil {
		return daemon.Status{}, err
	}
	defer func() { _ = store.Close() }()

	stats, err := store.Stats(ctx)
	if err != nil {
		return daemon.Status{}, err
	}

	bus, err := events.Connect(ctx, h.config.NATSURL)
	if err != nil {
		return daemon.Status{}, err
	}
	defer func() { _ = bus.Close() }()

	stream, err := bus.JetStream().StreamInfo(events.StreamName)
	if err != nil {
		return daemon.Status{}, err
	}

	result := daemon.Status{
		StartedAt: h.startedAt, HTTPAddress: h.config.HTTPAddress,
		Pipeline: daemon.PipelineStats{
			Accessions: stats.Accessions, OutboxPending: stats.OutboxPending,
			OutboxPublished: stats.OutboxPublished, Failures: stats.Failures,
		},
		StreamMessages: stream.State.Msgs, StreamBytes: stream.State.Bytes,
		Consumers: nil, IndexImport: h.activeIndexImport(), LastPreview: h.lastIndexPreview(),
	}

	for _, durable := range []string{
		events.SelectionDurable, events.SubmissionDurable, events.RequestedDurable,
		events.OwnershipHistoryDurable,
		events.ExtractionDurable, events.OwnershipProcessDurable,
	} {
		consumer, consumerErr := ConsumerStatus(ctx, bus, durable)
		if errors.Is(consumerErr, nats.ErrConsumerNotFound) {
			continue
		}

		if consumerErr != nil {
			return daemon.Status{}, consumerErr
		}

		result.Consumers = append(result.Consumers, consumer)
	}

	return result, nil
}

// ConsumerStatus reads the queue without consuming or acknowledging messages.
func ConsumerStatus(ctx context.Context, bus *events.NATS, durable string) (daemon.ConsumerStatus, error) {
	info, err := bus.JetStream().ConsumerInfo(events.StreamName, durable, nats.Context(ctx))
	if err != nil {
		return daemon.ConsumerStatus{}, err
	}

	return daemon.ConsumerStatus{
		Name: durable, Pending: info.NumPending,
		InFlight: info.NumAckPending, Redelivered: info.NumRedelivered,
	}, nil
}

func (h *adminHandler) startIndexImport(ctx context.Context,
	request *daemon.IndexImportRequest,
) (bool, error) {
	if request == nil {
		return false, errors.New("index import request is required")
	}

	config := edgar.Config{
		IndexesDirectory: h.config.IndexDirectory,
		MasterPath:       h.config.MasterPath,
		PollingDB:        h.config.PollingDB,
		NATSURL:          h.config.NATSURL,
		File:             request.File,
		Latest:           request.Latest,
		Year:             request.Year,
		FromYear:         request.FromYear,
		ToYear:           request.ToYear,
		DryRun:           request.DryRun,
		Progress:         nil,
	}
	if err := config.Validate(); err != nil {
		return false, err
	}

	now := time.Now().UTC()

	h.mu.Lock()
	if h.active != nil {
		h.mu.Unlock()

		return false, errors.New("an index import is already running")
	}

	h.active = &daemon.IndexImportStatus{
		State: "accepted", Phase: "starting",
		StartedAt: now, UpdatedAt: now,
	}
	h.mu.Unlock()

	config.Progress = h.updateIndexImport

	h.imports.Go(func() { h.runIndexImport(ctx, config) })

	return true, nil
}

func (h *adminHandler) runIndexImport(ctx context.Context,
	config edgar.Config,
) {
	logger := h.logger
	if logger == nil {
		logger = slog.Default()
	}

	logger = logger.With("role", "index-import")
	logger.Info("index import accepted")

	importer := h.importer
	if importer == nil {
		importer = edgar.RunIndex
	}

	ctx = ctxlog.WithLogger(ctx, logger)

	err := importer(ctx, config, logger)
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("index import failed", "error", err)
	} else if err == nil {
		logger.Info("index import complete")
	}

	h.mu.Lock()
	if config.DryRun {
		preview := *h.active
		preview.State = "complete"

		preview.UpdatedAt = time.Now().UTC()
		if err != nil {
			preview.State = "failed"
			preview.Error = err.Error()
		}

		h.lastPreview = &preview
	}

	h.active = nil
	h.mu.Unlock()
}

func (h *adminHandler) updateIndexImport(progress edgar.Progress) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.active == nil {
		return
	}

	h.active.State = "running"
	h.active.Phase = progress.Phase
	h.active.UpdatedAt = time.Now().UTC()
	h.active.Files = progress.Files
	h.active.Examined = progress.Examined
	h.active.Queued = progress.Queued
	h.active.Duplicates = progress.Duplicates
}

func (h *adminHandler) lastIndexPreview() *daemon.IndexImportStatus {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.lastPreview
}

func (h *adminHandler) activeIndexImport() *daemon.IndexImportStatus {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.active == nil {
		return nil
	}

	active := *h.active

	return &active
}

func (h *adminHandler) listFailures(ctx context.Context,
	request daemon.Request,
) ([]daemon.Failure, error) {
	if request.Limit <= 0 || request.Limit > daemon.MaxFailureLimit {
		request.Limit = 50
	}

	store, err := pollingstore.OpenExisting(ctx, h.config.PollingDB)
	if err != nil {
		return nil, err
	}
	defer func() { _ = store.Close() }()

	rows, err := store.WorkFailures(ctx, request.Stage)
	if err != nil {
		return nil, err
	}

	if len(rows) > request.Limit {
		rows = rows[:request.Limit]
	}

	result := make([]daemon.Failure, 0, len(rows))
	for _, row := range rows {
		result = append(result, daemon.Failure{
			Stage: displayFailureStage(row.Stage), AccessionNumber: row.AccessionNumber,
			Attempts: row.Attempts, LastFailedAt: row.LastFailedAt,
			LastError: row.LastError,
		})
	}

	return result, nil
}

func (h *adminHandler) retryFailures(ctx context.Context,
	stage string,
) (int, error) {
	if stage != "download" && stage != "process" && stage != "ownership" {
		return 0,
			errors.New("stage must be download, process, or ownership")
	}

	store, err := pollingstore.OpenExisting(ctx, h.config.PollingDB)
	if err != nil {
		return 0, err
	}
	defer func() { _ = store.Close() }()

	bus, err := events.Connect(ctx, h.config.NATSURL)
	if err != nil {
		return 0, err
	}
	defer func() { _ = bus.Close() }()

	count, err := polling.RetryWorkFailures(ctx, store, stage, bus)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func displayFailureStage(stage string) string {
	if stage == events.OwnershipProcessStage {
		return "ownership"
	}

	return stage
}
