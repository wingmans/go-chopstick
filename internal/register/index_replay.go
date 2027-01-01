package register

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

// ImportIndexFile validates a reviewed file without retaining it in preview mode.
func (r Register) ImportIndexFile(ctx context.Context, path string, noop bool, out io.Writer) error {
	set, err := constituents.LoadJSON(path)
	if err != nil {
		return err
	}

	action := "Would import"

	if noop {
		err = ValidateIndexSet(set)
	} else {
		action = "Imported"
		err = r.ImportIndex(ctx, *set, "", out)
	}

	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "%s %d members of %s as of %s\n", action, len(set.Members), set.Name, set.AsOf)

	return err
}

// ImportIndex retains a reviewed snapshot, updates Register and publishes the latest set.
func (r Register) ImportIndex(ctx context.Context, set constituents.Set, exportPath string, output io.Writer) error {
	if err := ValidateIndexSet(&set); err != nil {
		return err
	}

	root := filepath.Dir(r.Database)
	archive := indexArchive(root, set.Name)

	path := filepath.Join(archive, set.AsOf+".json")
	if err := writeIndexFile(path, &set, false); errors.Is(err, os.ErrExist) {
		retained, err := constituents.LoadJSON(path)
		if err != nil {
			return err
		}

		if err := ValidateIndexSet(retained); err != nil {
			return err
		}

		if err := compareIndexSnapshots(*retained, set); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	index, err := indexDefinition(reviewedIndexes(), set.Name)
	if err != nil {
		return err
	}

	db, err := sqlite.OpenExisting(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	if err := saveIndexSet(ctx, db, index, set); err != nil {
		return fmt.Errorf("store %s: %w", path, err)
	}

	q := dbgen.New(db)
	if _, err := publishCurrentSet(ctx, q, root, index, exportPath); err != nil {
		return err
	}

	history, err := loadIndexHistory(ctx, q, index, set.AsOf)
	if err != nil {
		return err
	}

	printIndexChanges(output, history)

	return nil
}

// ReprocessIndexes replays retained snapshots and restores the current JSON sets offline.
func (r Register) ReprocessIndexes(ctx context.Context, id string, noop bool, output io.Writer) error {
	indexes := reviewedIndexes()
	if id != "" {
		index, err := indexDefinition(indexes, id)
		if err != nil {
			return err
		}

		indexes = []Index{index}
	}

	root := filepath.Dir(r.Database)
	total := 0

	for _, index := range indexes {
		files, err := indexFiles(indexArchive(root, index.ID))
		if err != nil {
			return err
		}

		total += len(files)
		if !noop && len(files) > 0 {
			if err := r.replayIndex(ctx, index, files, output); err != nil {
				return err
			}
		}
	}

	action := "Replayed"
	if noop {
		action = "Would replay"
	}

	_, err := fmt.Fprintf(output, "%s %d retained index snapshots\n", action, total)

	return err
}

func indexFiles(archive string) ([]string, error) {
	entries, err := os.ReadDir(archive)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	var files []string

	for _, entry := range entries {
		if entry.Type().IsRegular() && filepath.Ext(entry.Name()) == ".json" {
			files = append(files, filepath.Join(archive, entry.Name()))
		}
	}

	return files, nil
}

func (r Register) replayIndex(ctx context.Context, index Index, files []string, output io.Writer) error {
	root := filepath.Dir(r.Database)

	db, err := sqlite.OpenExisting(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	for _, path := range files {
		set, err := constituents.LoadJSON(path)
		if err != nil {
			return err
		}

		if set.Name != index.ID || filepath.Base(path) != set.AsOf+".json" {
			return fmt.Errorf("snapshot identity does not match %s", path)
		}

		if err := ValidateIndexSet(set); err != nil {
			return fmt.Errorf("validate %s: %w", path, err)
		}

		if err := saveIndexSet(ctx, db, index, *set); err != nil {
			return fmt.Errorf("store %s: %w", path, err)
		}
	}

	latest, err := publishCurrentSet(ctx, dbgen.New(db), root, index, "")
	if err != nil {
		return err
	}

	fmt.Fprintf(output, "%s: replayed %d snapshots; latest %s (%d securities)\n",
		index.Name, len(files), latest.AsOf, len(latest.Members))

	return nil
}

func publishCurrentSet(ctx context.Context, q *dbgen.Queries, root string, index Index, exportPath string) (constituents.Set, error) {
	rows, err := q.ListIndexSnapshots(ctx, index.ID)
	if err != nil {
		return constituents.Set{}, err
	}

	if len(rows) == 0 {
		return constituents.Set{}, fmt.Errorf("no stored snapshots for %s", index.Name)
	}

	latest, err := loadIndexSet(ctx, q, rows[0])
	if err != nil {
		return constituents.Set{}, err
	}

	latest.Benchmark = index.YahooTicker

	currentPath := filepath.Join(root, "sets", index.ID+".json")
	if err := writeIndexFile(currentPath, &latest, true); err != nil {
		return constituents.Set{}, err
	}

	if exportPath != "" && filepath.Clean(exportPath) != filepath.Clean(currentPath) {
		if err := writeIndexFile(exportPath, &latest, true); err != nil {
			return constituents.Set{}, err
		}
	}

	return latest, nil
}

func indexArchive(root, id string) string {
	return filepath.Join(root, "cache", "constituents", id)
}

func writeIndexFile(path string, set *constituents.Set, replace bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	file, err := os.CreateTemp(dir, ".snapshot-*")
	if err != nil {
		return err
	}

	defer func() { _ = os.Remove(file.Name()) }()

	writeErr := set.WriteJSON(file)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	if replace {
		return os.Rename(file.Name(), path)
	}
	// Publish the complete file atomically, preserving any existing observation.
	return os.Link(file.Name(), path)
}

func printIndexChanges(output io.Writer, history IndexHistory) {
	set, changes := history.Snapshot, history.Changes
	fmt.Fprintf(output, "%s %s: %d securities", history.Index.Name, set.AsOf, len(set.Members))

	if history.PreviousDate == "" {
		fmt.Fprintln(output, " (baseline)")

		return
	}

	fmt.Fprintf(output, "; %d added, %d removed, %d renamed since %s\n",
		len(changes.Added), len(changes.Removed), len(changes.Renamed), history.PreviousDate)

	for _, member := range changes.Added {
		fmt.Fprintf(output, "  Added %s (%s)\n", member.Ticker, member.Name)
	}

	for _, member := range changes.Removed {
		fmt.Fprintf(output, "  Removed %s (%s)\n", member.Ticker, member.Name)
	}

	for _, change := range changes.Renamed {
		fmt.Fprintf(output, "  Renamed %s to %s (%s)\n", change.From.Ticker, change.To.Ticker, change.To.Name)
	}
}
