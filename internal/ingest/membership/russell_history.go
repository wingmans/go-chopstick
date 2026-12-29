package membership

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/ingest/membership/internal/ishares"
	"wingmans/chopstick/internal/platform/appdata"
)

// RussellMembers reads the latest verified holdings without refreshing them.
// Return the original row count so callers can report all exclusions once.
func RussellMembers(root appdata.Dir, index string) (constituents.Set, int, error) {
	fund, err := ishares.Lookup(index)
	if err != nil {
		return constituents.Set{}, 0, err
	}

	s, err := latestRussell(root.Path("raw", "constituents", index))
	if err != nil {
		return constituents.Set{}, 0, err
	}

	if s.AsOf == "" {
		return constituents.Set{}, 0, errors.New("no retained snapshot")
	}

	if s.Index != index || s.Fund != fund.Symbol {
		return constituents.Set{}, 0, fmt.Errorf("wrong index or fund in %s", s.filename())
	}

	return s.members(true), s.RowCount, nil
}

// RussellFile identifies the last retained revision for one observation date.
type RussellFile struct {
	Date   string
	path   string
	index  string
	symbol string
}

// RussellSnapshots lists local observations newest first. Only the selected
// dates need to be decoded, even when the archive spans years.
func RussellSnapshots(root, index string) ([]RussellFile, error) {
	fund, err := ishares.Lookup(index)
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(root, "raw", "constituents", index)

	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	var files []RussellFile

	for _, entry := range slices.Backward(entries) {
		name := entry.Name()
		if filepath.Ext(name) != ".json" {
			continue
		}

		date, _, _ := strings.Cut(name, "_")
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return nil, fmt.Errorf("invalid snapshot filename %q: %w", name, err)
		}

		// Reverse filename order puts the newest UTC fetch first for a date.
		if len(files) == 0 || files[len(files)-1].Date != date {
			files = append(files, RussellFile{Date: date, path: filepath.Join(dir, name), index: index, symbol: fund.Symbol})
		}
	}

	return files, nil
}

// Holdings includes unmatched and unlisted holdings for read-only browsing.
func (file RussellFile) Holdings() (constituents.Set, error) {
	return file.members(false)
}

// ListedMembers restricts ticker lookup to listed holdings with SEC matches.
func (file RussellFile) ListedMembers() (constituents.Set, error) {
	return file.members(true)
}

func (file RussellFile) members(listedOnly bool) (constituents.Set, error) {
	s, err := readRussell(file.path)
	if err != nil {
		return constituents.Set{}, err
	}

	if s.Index != file.index || s.Fund != file.symbol {
		return constituents.Set{}, fmt.Errorf("wrong index or fund in %s", s.filename())
	}

	return s.members(listedOnly), nil
}

func (s russellSnapshot) members(listedOnly bool) constituents.Set {
	type listing struct{ ticker, cik string }

	positions := make(map[listing]int)

	set := constituents.Set{Name: s.Index, Benchmark: s.Fund, AsOf: s.AsOf, Source: s.SourceURL}
	for _, h := range s.Holdings {
		if listedOnly && (h.CIK == "" || h.Unlisted() || h.Exchange == "" || h.Exchange == "-") {
			continue
		}

		member := constituents.Member{
			Ticker: h.Ticker, CIK: h.CIK, Name: h.Name, ISIN: h.ISIN,
		}
		if listedOnly {
			key := listing{h.Ticker, h.CIK}
			if i, found := positions[key]; found {
				// Prefer the position with a reported weight for the display name.
				if h.WeightPct != "" {
					set.Members[i] = member
				}

				continue
			}

			positions[key] = len(set.Members)
		}

		set.Members = append(set.Members, member)
	}

	return set
}

func (s russellSnapshot) filename() string {
	return s.AsOf + "_" + s.FetchedAt.UTC().Format("20060102T150405.000000000Z") + "_" + s.SHA256 + ".json"
}

func (s russellSnapshot) publish(root appdata.Dir) (string, bool, error) {
	dir := root.Path("raw", "constituents", s.Index)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", false, err
	}

	latest, err := latestRussell(dir)
	if err != nil {
		return "", false, err
	}

	if latest.AsOf != "" {
		if latest.Index != s.Index || latest.Fund != s.Fund {
			return "", false, fmt.Errorf("wrong index or fund in %s", latest.filename())
		}

		if s.AsOf < latest.AsOf {
			return "", false, fmt.Errorf("source date %s precedes retained date %s", s.AsOf, latest.AsOf)
		}

		if s.SHA256 == latest.SHA256 {
			return filepath.Join(dir, latest.filename()), false, nil
		}

		if s.AsOf == latest.AsOf && !s.FetchedAt.After(latest.FetchedAt) {
			return "", false, errors.New("fetch time does not follow latest correction")
		}
	}

	path := filepath.Join(dir, s.filename())
	if err := s.write(path); err != nil {
		return "", false, err
	}

	return path, true, nil
}

func latestRussell(dir string) (russellSnapshot, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return russellSnapshot{}, err
	}

	// ReadDir sorts by name, which orders observations by date and UTC fetch time.
	var name string

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".json" {
			name = entry.Name()
		}
	}

	if name == "" {
		return russellSnapshot{}, nil
	}

	return readRussell(filepath.Join(dir, name))
}

func readRussell(path string) (russellSnapshot, error) {
	name := filepath.Base(path)

	data, err := os.ReadFile(path)
	if err != nil {
		return russellSnapshot{}, err
	}

	var latest russellSnapshot
	if err := json.Unmarshal(data, &latest); err != nil {
		return russellSnapshot{}, fmt.Errorf("decode %s: %w", name, err)
	}

	if err := latest.verify(name); err != nil {
		return russellSnapshot{}, fmt.Errorf("verify %s: %w", name, err)
	}

	return latest, nil
}

func (s russellSnapshot) verify(name string) error {
	if _, err := time.Parse(time.DateOnly, s.AsOf); err != nil {
		return err
	}

	if s.FormatVersion != 1 || s.SourceURL == "" || s.FetchedAt.IsZero() || s.filename() != name {
		return errors.New("invalid snapshot metadata")
	}

	resolved := 0

	for _, row := range s.Holdings {
		if row.CIK != "" {
			resolved++
		}
	}

	if s.RowCount != len(s.Holdings) || s.RowCount == 0 || s.Resolved != resolved ||
		s.Unresolved != s.RowCount-resolved || s.Unmatched != s.Unresolved-s.Ambiguous ||
		s.Unmatched < 0 || s.Ambiguous < 0 {
		return errors.New("invalid resolution counts")
	}

	digest, err := s.digest()
	if err != nil {
		return err
	}

	if digest != s.SHA256 {
		return errors.New("holdings digest mismatch")
	}

	return nil
}

func (s russellSnapshot) write(path string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".holdings-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()

	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")

	if err := errors.Join(encoder.Encode(s), tmp.Close()); err != nil {
		return err
	}

	return os.Link(tmp.Name(), path)
}
