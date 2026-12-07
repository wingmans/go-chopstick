package register

import (
	"context"
	"slices"

	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/register/dbgen"
)

type BatchStatus struct {
	ID, State, StartedAt, FinishedAt, LastError string
	Attempts, Processed, Total                  int
}

// BatchStatus reports retained files even if their projection has been lost.
func (r Register) BatchStatus(ctx context.Context) ([]BatchStatus, error) {
	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return nil, setupError(err)
	}
	defer func() { _ = db.Close() }()

	files, err := r.files()
	if err != nil {
		return nil, err
	}

	rows, err := dbgen.New(db).BatchStatuses(ctx)
	if err != nil {
		return nil, err
	}

	known := make(map[string]BatchStatus, len(files))

	for _, row := range rows {
		status := BatchStatus{
			ID: row.BatchID, StartedAt: row.StartedAt.String, FinishedAt: row.FinishedAt.String,
			LastError: row.LastError.String, Attempts: int(row.Attempts.Int64),
			Processed: int(row.Processed.Int64), Total: int(row.Total.Int64),
		}
		if row.Applied {
			status.State = "applied"
		}

		known[status.ID] = status
	}

	result := make([]BatchStatus, 0, len(files))
	for _, file := range slices.Backward(files) {
		status := known[file.id()]

		status.ID = file.id()
		if status.State == "" {
			status.State = file.state
		}

		result = append(result, status)
	}

	return result, nil
}
