package register

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	pending  = "pending"
	accepted = "accepted"
	rejected = "rejected"
)

var batchName = regexp.MustCompile(`^[0-9]{12}-[0-9a-f]{64}\.json$`)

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
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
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
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return file, false, err
	}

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
	dir := filepath.Dir(destination)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	source := r.path(file)
	if err := os.Rename(source, destination); err != nil {
		return err
	}

	return errors.Join(syncDirectory(dir), syncDirectory(filepath.Dir(source)))
}

func (r Register) readBatch(file batchFile) (batch, error) {
	raw, err := os.ReadFile(r.path(file))
	if err != nil {
		return batch{}, err
	}

	if want := fmt.Sprintf("%x.json", sha256.Sum256(raw)); file.name[13:] != want {
		return batch{}, fmt.Errorf("register batch %s has a checksum mismatch", file.id())
	}

	return decodeBatch(raw)
}
