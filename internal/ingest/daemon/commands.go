// Package daemon defines the local command contract for the ingest worker.
package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"wingmans/chopstick/internal/platform/transport"
)

const (
	// DefaultAddress is the local ingest command address.
	DefaultAddress = "127.0.0.1:8084"

	MaxFailureLimit = 500

	CommandStatus        = "status"
	CommandListFailures  = "failures.list"
	CommandRetryFailures = "failures.retry"
	CommandImportIndex   = "index.import"
	CommandIndexStatus   = "index.status"
	CommandDownload      = "filing.download"
)

// Request is one command sent to the ingest worker.
type Request struct {
	Command     string              `json:"command"`
	Stage       string              `json:"stage,omitempty"`
	Limit       int                 `json:"limit,omitempty"`
	IndexImport *IndexImportRequest `json:"index_import,omitempty"`
	Accession   string              `json:"accession,omitempty"`
}

// Response is one command result returned by the ingest worker.
type Response struct {
	Status      *Status              `json:"status,omitempty"`
	IndexImport *IndexImportResponse `json:"index_import,omitempty"`
	IndexStatus *IndexStatusResponse `json:"index_status,omitempty"`
	Failures    []Failure            `json:"failures,omitempty"`
	Retried     int                  `json:"retried,omitempty"`
	Error       string               `json:"error,omitempty"`
}

// IndexImportRequest selects local quarterly index files for ingestion.
type IndexImportRequest struct {
	File     string `json:"file,omitempty"`
	Latest   bool   `json:"latest,omitempty"`
	Year     int    `json:"year,omitempty"`
	FromYear int    `json:"from_year,omitempty"`
	ToYear   int    `json:"to_year,omitempty"`
	DryRun   bool   `json:"dry_run,omitempty"`
}

// IndexImportResponse acknowledges a daemon-owned import.
type IndexImportResponse struct {
	Accepted bool `json:"accepted"`
}

// IndexStatusResponse describes local index inventory and import coverage.
type IndexStatusResponse struct {
	LastPreview      *IndexImportStatus  `json:"last_preview,omitempty"`
	Directory        string              `json:"directory"`
	MasterPath       string              `json:"master_path"`
	MasterState      string              `json:"master_state"`
	AvailablePeriods []string            `json:"available_periods"`
	MissingPeriods   []string            `json:"missing_periods"`
	ImportedPeriods  []string            `json:"imported_periods"`
	LastImport       *IndexImportSummary `json:"last_import,omitempty"`
	ActiveImport     *IndexImportStatus  `json:"active_import,omitempty"`
}

// IndexImportSummary describes the last selection committed to the work store.
type IndexImportSummary struct {
	CommittedAt time.Time `json:"committed_at"`
	Files       []string  `json:"files"`
	Periods     []string  `json:"periods"`
	Examined    int       `json:"examined"`
	Queued      int       `json:"queued"`
	Duplicates  int       `json:"duplicates"`
}

// PipelineStats contains durable ingestion and failure counts.
type PipelineStats struct {
	Accessions      int64 `json:"accessions"`
	OutboxPending   int64 `json:"outbox_pending"`
	OutboxPublished int64 `json:"outbox_published"`
	Failures        int64 `json:"failures"`
}

// ConsumerStatus describes one durable JetStream consumer.
type ConsumerStatus struct {
	Name        string `json:"name"`
	Pending     uint64 `json:"pending"`
	InFlight    int    `json:"in_flight"`
	Redelivered int    `json:"redelivered"`
}

// IndexImportStatus is the currently running index import, when present.
type IndexImportStatus struct {
	Error      string    `json:"error,omitempty"`
	State      string    `json:"state"`
	Phase      string    `json:"phase"`
	StartedAt  time.Time `json:"started_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Files      int       `json:"files"`
	Examined   int       `json:"examined"`
	Queued     int       `json:"queued"`
	Duplicates int       `json:"duplicates"`
}

// Status is the live state reported by the ingest worker.
type Status struct {
	LastPreview    *IndexImportStatus `json:"last_preview,omitempty"`
	StartedAt      time.Time          `json:"started_at"`
	HTTPAddress    string             `json:"http_address"`
	Pipeline       PipelineStats      `json:"pipeline"`
	StreamMessages uint64             `json:"stream_messages"`
	StreamBytes    uint64             `json:"stream_bytes"`
	Consumers      []ConsumerStatus   `json:"consumers"`
	IndexImport    *IndexImportStatus `json:"index_import,omitempty"`
}

// Failure is the operator-facing view of an unresolved pipeline failure.
type Failure struct {
	Stage           string    `json:"stage"`
	AccessionNumber string    `json:"accession_number"`
	Attempts        int       `json:"attempts"`
	LastFailedAt    time.Time `json:"last_failed_at"`
	LastError       string    `json:"last_error"`
}

// Send sends one command to the ingest worker and waits for its response.
func Send(
	ctx context.Context,
	address string,
	request Request,
) (Response, error) {
	payload, err := json.Marshal(request)
	if err != nil {
		return Response{}, fmt.Errorf("encode command: %w", err)
	}

	payload, err = transport.Exchange(ctx, address, payload)
	if err != nil {
		return Response{}, err
	}

	var response Response
	if err := json.Unmarshal(payload, &response); err != nil {
		return Response{}, fmt.Errorf("decode command response: %w", err)
	}

	if response.Error != "" {
		return Response{}, errors.New(response.Error)
	}

	return response, nil
}

func PipelineStatus(ctx context.Context, address string) (*Status, error) {
	response, err := Send(ctx, address, Request{Command: CommandStatus})
	if err == nil && response.Status == nil {
		return nil, errors.New("ingest returned an empty status")
	}

	return response.Status, err
}

func ListFailures(ctx context.Context, address, stage string, limit int) ([]Failure, error) {
	response, err := Send(ctx, address, Request{Command: CommandListFailures, Stage: stage, Limit: limit})

	return response.Failures, err
}

// PreviewRetry returns a lower bound when the listing reaches the daemon limit.
func PreviewRetry(ctx context.Context, address, stage string) (count int, limited bool, err error) {
	rows, err := ListFailures(ctx, address, stage, MaxFailureLimit)
	if err != nil {
		return 0, false, err
	}

	return len(rows), len(rows) == MaxFailureLimit, nil
}

func RetryFailures(ctx context.Context, address, stage string) (int, error) {
	response, err := Send(ctx, address, Request{Command: CommandRetryFailures, Stage: stage})

	return response.Retried, err
}

func ImportIndex(ctx context.Context, address string, selection IndexImportRequest) error {
	response, err := Send(ctx, address, Request{Command: CommandImportIndex, IndexImport: &selection})
	if err != nil {
		return err
	}

	if response.IndexImport == nil || !response.IndexImport.Accepted {
		return errors.New("ingest did not accept the index import")
	}

	return nil
}

func IndexStatus(ctx context.Context, address string) (*IndexStatusResponse, error) {
	response, err := Send(ctx, address, Request{Command: CommandIndexStatus})
	if err == nil && response.IndexStatus == nil {
		return nil, errors.New("ingest returned an empty index status")
	}

	return response.IndexStatus, err
}

func RequestDownload(ctx context.Context, address, accession string) error {
	_, err := Send(ctx, address, Request{Command: CommandDownload, Accession: accession})

	return err
}
