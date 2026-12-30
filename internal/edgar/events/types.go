package events

import (
	"context"
	"time"
)

const (
	SelectionDurable        = "edgar-selection-v1"
	SubmissionDurable       = "edgar-download-v2"
	RequestedDurable        = "edgar-requested-v1"
	OwnershipHistoryDurable = "edgar-ownership-history-v1"
	ExtractionDurable       = "edgar-process-v1"
	OwnershipProcessStage   = "ownership-process"
	OwnershipProcessDurable = "edgar-ownership-process-v1"
	defaultAttempts         = 5
	progressEvery           = 5 * time.Second
)

// FailureStore persists the current error state for pipeline work.
type FailureStore interface {
	RecordWorkFailure(ctx context.Context, stage, accession, subject string,
		payload []byte, workErr error) (int, error)
	ResolveWorkFailure(ctx context.Context, stage, accession string) error
}
