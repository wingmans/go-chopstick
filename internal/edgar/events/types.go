package events

import (
	"context"
	"time"
)

const (
	SelectionDurable        = "edgar-selection-v1"
	SubmissionDurable       = "edgar-download-v2"
	ExtractionDurable       = "edgar-process-v1"
	OwnershipDurable        = "edgar-ownership-v1"
	OwnershipProcessStage   = "ownership-process"
	OwnershipProcessDurable = "edgar-ownership-process-v1"
	NewsDurable             = "edgar-news-v2"
	defaultAttempts         = 5
	progressEvery           = 5 * time.Second
)

// FailureStore persists the current error state for pipeline work.
type FailureStore interface {
	RecordWorkFailure(ctx context.Context, stage, accession, subject string,
		payload []byte, workErr error) (int, error)
	ResolveWorkFailure(ctx context.Context, stage, accession string) error
}
