package register

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"time"

	"wingman.com/chopstick/internal/register/dbgen"
)

func (r Register) Import(ctx context.Context, path string, output io.Writer) error {
	return r.withWriteLock(ctx, func(db *sql.DB, files []batchFile) error {
		file, added, err := r.retain(path, files)
		if err != nil {
			return err
		}

		if added {
			files = append(files, file)
			fmt.Fprintf(output, "%s retained\n", file.id())
		} else if file.state == rejected {
			return fmt.Errorf("batch %s was rejected; inspect register status and submit corrected input", file.id())
		}

		return r.refresh(ctx, db, files, output)
	})
}

func (r Register) Refresh(ctx context.Context, output io.Writer) error {
	return r.withWriteLock(ctx, func(db *sql.DB, files []batchFile) error {
		return r.refresh(ctx, db, files, output)
	})
}

func (r Register) Replay(ctx context.Context, output io.Writer) error {
	return r.withWriteLock(ctx, func(db *sql.DB, files []batchFile) error {
		if err := verifyReceipts(ctx, db, files); err != nil {
			return err
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}

		defer func() { _ = tx.Rollback() }()

		queries := dbgen.New(tx)
		for _, deleteRows := range []func(context.Context) error{
			queries.DeleteAssociations, queries.DeleteListings, queries.DeleteSecurities,
			queries.DeleteEntities, queries.DeleteReceipts,
		} {
			if err := deleteRows(ctx); err != nil {
				return fmt.Errorf("clear register projection: %w", err)
			}
		}

		replayed := 0

		for _, file := range files {
			if file.state != accepted {
				continue
			}

			progress := batchProgress{file: file, output: output}

			data, err := r.readBatch(file)
			if err != nil {
				progress.report("replay failed", err)

				return fmt.Errorf("replay %s: %w", file.id(), err)
			}

			progress.total = data.count()
			progress.report("replaying", nil)

			if err := applyBatch(ctx, queries, data, progress.advance); err != nil {
				progress.report("replay failed", err)

				return fmt.Errorf("replay %s: %w", file.id(), err)
			}

			if err := queries.RecordReceipt(ctx, file.id()); err != nil {
				return err
			}

			replayed++
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Fprintf(output, "Replayed %d accepted batches\n", replayed)

		return nil
	})
}

func (r Register) refresh(ctx context.Context, db *sql.DB, files []batchFile, output io.Writer) error {
	var rejectedBatches int

	for _, state := range []string{accepted, pending} {
		for _, file := range files {
			if file.state != state {
				continue
			}

			if err := r.applyUnrecordedBatch(ctx, db, file, output); err != nil {
				if state != pending || !errors.Is(err, errBatch) {
					return err
				}

				rejectedBatches++
			}
		}
	}

	if rejectedBatches > 0 {
		return fmt.Errorf("%d register batches rejected; see register status", rejectedBatches)
	}

	return nil
}

func (r Register) applyUnrecordedBatch(ctx context.Context, db *sql.DB, file batchFile, output io.Writer) error {
	queries := dbgen.New(db)

	applied, err := queries.HasReceipt(ctx, file.id())
	if err != nil || applied {
		return err
	}

	if err := queries.StartAttempt(ctx, dbgen.StartAttemptParams{BatchID: file.id(), StartedAt: timestamp()}); err != nil {
		return err
	}

	progress := batchProgress{file: file, output: output}
	workErr := r.applyArchivedBatch(ctx, db, &progress)

	state := "applied"
	if workErr != nil {
		state = "retry pending"
		if file.state == pending && errors.Is(workErr, errBatch) {
			if err := r.move(file, rejected); err != nil {
				workErr = errors.Join(fmt.Errorf("retain rejected batch: %w", err), errors.New(workErr.Error()))
			} else {
				state = rejected
			}
		}
	}

	progress.report(state, workErr)

	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	diagnostic := ""
	if workErr != nil {
		diagnostic = workErr.Error()
	}

	err = queries.FinishAttempt(finishCtx, dbgen.FinishAttemptParams{
		BatchID: file.id(), FinishedAt: timestamp(), Processed: int64(progress.processed),
		Total: int64(progress.total), LastError: diagnostic,
	})
	if err != nil {
		return fmt.Errorf("record batch outcome for %s: %w", file.id(), err)
	}

	if workErr != nil {
		return fmt.Errorf("batch %s: %w", file.id(), workErr)
	}

	return nil
}

func (r Register) applyArchivedBatch(ctx context.Context, db *sql.DB, progress *batchProgress) error {
	file := progress.file
	progress.report("reading", nil)

	data, err := r.readBatch(file)
	if err != nil {
		return err
	}

	progress.total = data.count()
	progress.report("validating", nil)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	queries := dbgen.New(tx)
	if err := applyBatch(ctx, queries, data, progress.advance); err != nil {
		return err
	}

	if err := queries.RecordReceipt(ctx, file.id()); err != nil {
		return err
	}

	if file.state == pending {
		if err := r.move(file, accepted); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func verifyReceipts(ctx context.Context, db *sql.DB, files []batchFile) error {
	archived := make(map[string]bool, len(files))
	for _, file := range files {
		archived[file.id()] = file.state == accepted
	}

	ids, err := dbgen.New(db).Receipts(ctx)
	if err != nil {
		return err
	}

	for _, id := range ids {
		if !archived[id] {
			return fmt.Errorf("accepted register batch %s is missing from disk", id)
		}
	}

	return nil
}

func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}
