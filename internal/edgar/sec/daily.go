package sec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

func dailyDirectory(base string, day time.Time) string {
	return archiveURL(base, fmt.Sprintf("edgar/daily-index/%d/QTR%d", day.Year(), (day.Month()-1)/3+1))
}

// DailyPublications lists published master indexes, including late additions.
// Use the SEC directory rather than assuming a weekday is a filing day.
func DailyPublications(ctx context.Context, client *http.Client, cfg Config, quarter time.Time) ([]time.Time, error) {
	url := dailyDirectory(cfg.BaseURL, quarter) + "/index.json"

	response, err := newEDGARClientWithGate(client, cfg.UserAgent, cfg.RequestGate).get(ctx, url)
	if err != nil {
		return nil, err
	}

	defer func() { _ = response.Body.Close() }()

	var listing struct {
		Directory struct {
			Items []struct {
				Name string `json:"name"`
			} `json:"item"`
		} `json:"directory"`
	}
	if err := json.NewDecoder(response.Body).Decode(&listing); err != nil {
		return nil, fmt.Errorf("read daily index directory: %w", err)
	}

	if listing.Directory.Items == nil {
		return nil, errors.New("SEC daily index directory has no item list")
	}

	var days []time.Time

	for _, item := range listing.Directory.Items {
		day, err := time.Parse("master.20060102.idx", item.Name)
		if err == nil && day.Year() == quarter.Year() && (day.Month()-1)/3 == (quarter.Month()-1)/3 {
			days = append(days, day)
		}
	}

	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })

	return days, nil
}

// DailyIndex retains the original response only after validating every row.
func DailyIndex(ctx context.Context, client *http.Client, cfg Config, day time.Time) ([]EdgarIndex, error) {
	name := day.Format("master.20060102.idx")
	path := filepath.Join(cfg.Directory, name)

	raw, err := os.ReadFile(path)
	if err == nil {
		if records, parseErr := ParseDailyIndex(ctx, raw); parseErr == nil {
			return records, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	url := dailyDirectory(cfg.BaseURL, day) + "/" + name

	response, err := newEDGARClientWithGate(client, cfg.UserAgent, cfg.RequestGate).get(ctx, url)
	if err != nil {
		return nil, err
	}

	defer func() { _ = response.Body.Close() }()

	raw, err = io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read daily index: %w", err)
	}

	records, err := ParseDailyIndex(ctx, raw)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}

	if err := os.MkdirAll(cfg.Directory, 0o750); err != nil {
		return nil, err
	}

	file, err := os.CreateTemp(cfg.Directory, ".daily-*.part")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(file.Name()) }()

	_, err = file.Write(raw)
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, err
	}

	if err := os.Rename(file.Name(), path); err != nil {
		return nil, err
	}

	return records, nil
}

var submissionPath = regexp.MustCompile(`^edgar/data/[0-9]+/[0-9]{10}-[0-9]{2}-[0-9]{6}\.txt$`)

// ParseDailyIndex validates the raw daily index, including its header.
func ParseDailyIndex(ctx context.Context, raw []byte) ([]EdgarIndex, error) {
	_, body, ok := bytes.Cut(raw, []byte("CIK|Company Name|Form Type|Date Filed|File Name"))
	if !ok {
		return nil, errors.New("missing daily index header")
	}

	reader := NewIndexReader(bytes.NewReader(bytes.TrimLeft(body, " \r\n-")), IndexFilter{})

	var records []EdgarIndex

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			if len(records) == 0 {
				return nil, errors.New("empty daily index")
			}

			return records, nil
		}

		if err != nil {
			return nil, err
		}

		if !submissionPath.MatchString(record.FilingPath) {
			return nil, fmt.Errorf("invalid daily index filing path %q", record.FilingPath)
		}

		records = append(records, record)
	}
}

// RefreshQuarter refreshes one quarter without fetching other historical years.
func RefreshQuarter(ctx context.Context, client *http.Client, cfg Config, quarter time.Time) (string, error) {
	archives, err := QuarterlyArchives(quarter.Year(), quarter, cfg.BaseURL)
	if err != nil {
		return "", err
	}

	archive := archives[0]

	if cfg.ZipDirectory == "" {
		cfg.ZipDirectory = cfg.Directory
	}

	for _, dir := range []string{cfg.Directory, cfg.ZipDirectory} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return "", err
		}
	}

	source := newEDGARClientWithGate(client, cfg.UserAgent, cfg.RequestGate)
	if _, _, err := downloadArchive(ctx, source, cfg.Directory, cfg.ZipDirectory, archive, true); err != nil {
		return "", err
	}

	path := filepath.Join(cfg.Directory, archive.FileName)
	_, err = writeChecksumContext(ctx, path, "network", archive.URL)

	return path, err
}
