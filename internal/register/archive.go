package register

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/sqlite"
)

const (
	schemaVersion = 1
	pending       = "pending"
	accepted      = "accepted"
	rejected      = "rejected"
)

//go:embed schema.sql
var schema string

var batchName = regexp.MustCompile(`^[0-9]{12}-[0-9a-f]{64}\.json$`)

// Register contains the paths shared by the operator and viewer.
type Register struct {
	Database string
	raw      string
}

func At(root string) Register {
	return Register{
		Database: filepath.Join(root, "register.db"),
		raw:      filepath.Join(root, "register", "raw"),
	}
}

func (r Register) Setup(ctx context.Context) error {
	lock, err := appdata.AcquireLock(r.lockPath())
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()

	for _, state := range []string{pending, accepted, rejected} {
		if err := os.MkdirAll(filepath.Join(r.raw, state), 0o750); err != nil {
			return err
		}
	}

	db, _, err := sqlite.Initialize(ctx, r.Database, "register", schemaVersion, schema)
	if err != nil {
		return err
	}

	return db.Close()
}

func (r Register) Import(ctx context.Context, path string, output io.Writer) error {
	return r.write(ctx, func(db *sql.DB, files []batchFile) error {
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
	return r.write(ctx, func(db *sql.DB, files []batchFile) error {
		return r.refresh(ctx, db, files, output)
	})
}

func (r Register) Replay(ctx context.Context, output io.Writer) error {
	return r.write(ctx, func(db *sql.DB, files []batchFile) error {
		if err := verifyReceipts(ctx, db, files); err != nil {
			return err
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}

		defer func() { _ = tx.Rollback() }()

		_, err = tx.ExecContext(ctx, `
			DELETE FROM register_associations;
			DELETE FROM register_listings;
			DELETE FROM register_securities;
			DELETE FROM register_entities;
			DELETE FROM register_receipts;`)
		if err != nil {
			return err
		}

		replayed := 0

		for _, file := range files {
			if file.state != accepted {
				continue
			}

			progress := batchProgress{file: file, output: output}

			data, err := r.read(file)
			if err != nil {
				progress.report("replay failed", err)

				return fmt.Errorf("replay %s: %w", file.id(), err)
			}

			progress.total = data.count()
			progress.report("replaying", nil)

			if err := project(ctx, tx, data, progress.advance); err != nil {
				progress.report("replay failed", err)

				return fmt.Errorf("replay %s: %w", file.id(), err)
			}

			if err := recordReceipt(ctx, tx, file); err != nil {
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

func (r Register) lockPath() string {
	return filepath.Join(filepath.Dir(r.raw), "register.lock")
}

type batchFile struct {
	name  string
	state string
}

func (f batchFile) id() string {
	return strings.TrimSuffix(f.name, ".json")
}

func (r Register) path(f batchFile) string {
	return filepath.Join(r.raw, f.state, f.name)
}

func (r Register) files() ([]batchFile, error) {
	var files []batchFile

	seen := make(map[string]int)

	for _, state := range []string{pending, accepted, rejected} {
		entries, err := os.ReadDir(filepath.Join(r.raw, state))
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			if !batchName.MatchString(entry.Name()) {
				continue
			}

			sequence := entry.Name()[:12]
			if !entry.Type().IsRegular() {
				return nil, fmt.Errorf("invalid register archive entry %s/%s", state, entry.Name())
			}

			file := batchFile{name: entry.Name(), state: state}
			if previous, exists := seen[sequence]; exists {
				if files[previous].name != file.name || files[previous].state != pending {
					return nil, fmt.Errorf("duplicate register archive sequence %s", sequence)
				}
				// A reader can see the same file on both sides of an atomic move.
				files[previous] = file

				continue
			}

			seen[sequence] = len(files)
			files = append(files, file)
		}
	}

	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })

	return files, nil
}

func (r Register) retain(path string, files []batchFile) (batchFile, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return batchFile{}, false, err
	}

	digest := fmt.Sprintf("%x.json", sha256.Sum256(raw))
	for _, file := range files {
		if strings.HasSuffix(file.name, digest) {
			return file, false, nil
		}
	}

	var sequence int64
	if len(files) != 0 {
		_, err := fmt.Sscan(files[len(files)-1].name[:12], &sequence)
		if err != nil {
			return batchFile{}, false, err
		}
	}

	if sequence >= 999999999999 {
		return batchFile{}, false, errors.New("register archive sequence exhausted")
	}

	file := batchFile{name: fmt.Sprintf("%012d-%s", sequence+1, digest), state: pending}
	dir := filepath.Dir(r.path(file))

	staging, err := os.CreateTemp(dir, ".incoming-")
	if err != nil {
		return file, false, err
	}

	defer func() { _ = os.Remove(staging.Name()) }()

	_, writeErr := staging.Write(raw)
	if err := errors.Join(writeErr, staging.Sync(), staging.Close()); err != nil {
		return file, false, err
	}

	if err := os.Rename(staging.Name(), r.path(file)); err != nil {
		return file, false, err
	}

	return file, true, syncDirectory(dir)
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}

	return errors.Join(dir.Sync(), dir.Close())
}

func (r Register) move(file batchFile, state string) error {
	destination := r.path(batchFile{name: file.name, state: state})

	source := r.path(file)
	if err := os.Rename(source, destination); err != nil {
		return err
	}

	return errors.Join(syncDirectory(filepath.Dir(destination)), syncDirectory(filepath.Dir(source)))
}

func (r Register) read(file batchFile) (batch, error) {
	raw, err := os.ReadFile(r.path(file))
	if err != nil {
		return batch{}, err
	}

	if want := fmt.Sprintf("%x.json", sha256.Sum256(raw)); file.name[13:] != want {
		return batch{}, fmt.Errorf("register batch %s has a checksum mismatch", file.id())
	}

	return decodeBatch(raw)
}

func (r Register) write(ctx context.Context, run func(*sql.DB, []batchFile) error) error {
	if _, err := os.Stat(r.Database); err != nil {
		return setupError(err)
	}

	lock, err := appdata.AcquireLock(r.lockPath())
	if err != nil {
		return fmt.Errorf("register writer: %w", err)
	}

	defer func() { _ = lock.Close() }()

	db, err := sqlite.OpenExisting(ctx, r.Database, schemaVersion)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	files, err := r.files()
	if err != nil {
		return err
	}

	return run(db, files)
}

func setupError(err error) error {
	if sqlite.NeedsSetup(err) {
		return fmt.Errorf("register requires chop setup --register: %w", err)
	}

	return err
}

func (r Register) refresh(ctx context.Context, db *sql.DB, files []batchFile, output io.Writer) error {
	var rejectedBatches int

	for _, state := range []string{accepted, pending} {
		for _, file := range files {
			if file.state != state {
				continue
			}

			if err := r.apply(ctx, db, file, output); err != nil {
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

func (r Register) apply(ctx context.Context, db *sql.DB, file batchFile, output io.Writer) error {
	var applied bool

	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM register_receipts WHERE batch_id = ?)`,
		file.id()).Scan(&applied)
	if err != nil || applied {
		return err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO register_attempts(batch_id, started_at, attempts) VALUES (?, ?, 1)
		ON CONFLICT(batch_id) DO UPDATE SET started_at = excluded.started_at,
			attempts = attempts + 1, finished_at = '', processed = 0, total = 0, last_error = ''`,
		file.id(), timestamp())
	if err != nil {
		return err
	}

	progress := batchProgress{file: file, output: output}
	workErr := r.applyFile(ctx, db, &progress)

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

	_, err = db.ExecContext(finishCtx, `
		UPDATE register_attempts SET finished_at = ?, processed = ?, total = ?, last_error = ?
		WHERE batch_id = ?`, timestamp(), progress.processed, progress.total, diagnostic, file.id())
	if err != nil {
		return fmt.Errorf("record batch outcome for %s: %w", file.id(), err)
	}

	if workErr != nil {
		return fmt.Errorf("batch %s: %w", file.id(), workErr)
	}

	return nil
}

func (r Register) applyFile(ctx context.Context, db *sql.DB, progress *batchProgress) error {
	file := progress.file
	progress.report("reading", nil)

	data, err := r.read(file)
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

	if err := project(ctx, tx, data, progress.advance); err != nil {
		return err
	}

	if err := recordReceipt(ctx, tx, file); err != nil {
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

	rows, err := db.QueryContext(ctx, `SELECT batch_id FROM register_receipts`)
	if err != nil {
		return err
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}

		if !archived[id] {
			return fmt.Errorf("accepted register batch %s is missing from disk", id)
		}
	}

	return rows.Err()
}

func recordReceipt(ctx context.Context, tx *sql.Tx, file batchFile) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO register_receipts VALUES (?)`, file.id())

	return err
}

type batchProgress struct {
	file             batchFile
	output           io.Writer
	processed, total int
}

func (p *batchProgress) advance() {
	p.processed++
	if p.processed%100 == 0 || p.processed == p.total {
		p.report("validated", nil)
	}
}

func (p *batchProgress) report(phase string, err error) {
	fmt.Fprintf(p.output, "%s %s %d/%d", p.file.id(), phase, p.processed, p.total)

	if err != nil {
		fmt.Fprintf(p.output, " (%v)", err)
	}

	fmt.Fprintln(p.output)
}

func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}
