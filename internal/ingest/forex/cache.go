package forex

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"wingman.com/chopstick/internal/ingest/forex/internal/ecb"
	"wingman.com/chopstick/internal/ingest/forex/internal/store"
	"wingman.com/chopstick/internal/platform/appdata"
)

// Pair identifies a currency and its denomination.
type Pair = store.Pair

// RetainedPairs lists the pairs in the ECB cache, including after a database reset.
func RetainedPairs(root string) ([]Pair, error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("list ECB cache: %w", err)
	}

	var pairs []Pair

	for _, entry := range entries {
		currency, denomination, ok := strings.Cut(entry.Name(), "-")
		if entry.IsDir() && ok && ecb.IsCurrencyCode(currency) && ecb.IsCurrencyCode(denomination) {
			pairs = append(pairs, Pair{Currency: currency, Denomination: denomination})
		}
	}

	return pairs, nil
}

func lockCache(root string, config ecb.Config) (string, *appdata.Lock, error) {
	if strings.TrimSpace(root) == "" {
		return "", nil, errors.New("forex cache directory is required")
	}

	if !ecb.IsCurrencyCode(config.Currency) || !ecb.IsCurrencyCode(config.CurrencyDenom) {
		return "", nil, errors.New("forex cache requires two three-letter currency codes")
	}

	directory := filepath.Join(root, config.Currency+"-"+config.CurrencyDenom)

	lock, err := appdata.AcquireLock(filepath.Join(directory, ".lock"))
	if err != nil {
		return "", nil, fmt.Errorf("lock ECB cache %s: %w", directory, err)
	}

	return directory, lock, nil
}

func writeCache(directory string, config ecb.Config, raw []byte) error {
	path := filepath.Join(directory, config.StartPeriod+"_"+config.EndPeriod+".xml")

	file, err := os.CreateTemp(directory, ".incoming-*")
	if err != nil {
		return err
	}

	temporary := file.Name()
	defer func() { _ = os.Remove(temporary) }()

	_, writeErr := file.Write(raw)
	if writeErr == nil {
		writeErr = file.Sync()
	}

	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}

	return os.Rename(temporary, path)
}

func importCachedObservations(ctx context.Context, db *store.Store, directory string, config ecb.Config, skip map[string]struct{}) (int, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return 0, err
	}

	recovered := make(map[string]ecb.Observation)

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		if entry.IsDir() || filepath.Ext(entry.Name()) != ".xml" {
			continue
		}

		from, through, ok := strings.Cut(strings.TrimSuffix(entry.Name(), ".xml"), "_")
		if !ok || !validCacheRange(from, through) {
			return 0, fmt.Errorf("invalid ECB cache filename %q", entry.Name())
		}

		if outsideRange(from, through, config) {
			continue
		}

		batch := config
		batch.StartPeriod, batch.EndPeriod = from, through

		observations, err := readCache(filepath.Join(directory, entry.Name()), batch)
		if err != nil {
			return 0, err
		}

		for _, item := range observations {
			if _, exists := skip[item.Date]; !exists && !outsideRange(item.Date, item.Date, config) {
				recovered[item.Date] = item
			}
		}
	}

	if len(recovered) == 0 {
		return 0, nil
	}

	if err := saveObservations(ctx, db, config, slices.Collect(maps.Values(recovered))); err != nil {
		return 0, fmt.Errorf("save cached ECB rates: %w", err)
	}

	return len(recovered), nil
}

func readCache(path string, config ecb.Config) ([]ecb.Observation, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	observations, err := ecb.ParseObservations(file, config)
	if err != nil {
		return nil, fmt.Errorf("read ECB cache %s: %w", path, err)
	}

	return observations, nil
}

func validCacheRange(from, through string) bool {
	_, fromErr := time.Parse(time.DateOnly, from)
	_, throughErr := time.Parse(time.DateOnly, through)

	return fromErr == nil && throughErr == nil && from <= through
}

func outsideRange(from, through string, config ecb.Config) bool {
	return through < config.StartPeriod || (config.EndPeriod != "" && from > config.EndPeriod)
}
