package prices

import (
	"cmp"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	pricestore "wingman.com/chopstick/internal/ingest/prices/internal/store"
)

const (
	batchRecordPrice  = "price"
	batchRecordAction = "action"
)

// batchRecovery contains the usable prefix reconstructed from retained batches.
type batchRecovery struct {
	From    time.Time
	Through time.Time
	Prices  []pricestore.Price
	Actions []pricestore.CorporateAction
	Paths   []string
}

type csvBatchStore struct {
	root string
}

func newCSVBatchStore(root string) (*csvBatchStore, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, errors.New("CSV batch directory is required")
	}

	return &csvBatchStore{root: filepath.Clean(root)}, nil
}

func (store *csvBatchStore) Write(
	ctx context.Context,
	item pricestore.WorkItem,
	prices []pricestore.Price,
	actions []pricestore.CorporateAction,
) (string, error) {
	if !tickerPattern.MatchString(item.Security.Symbol) {
		return "", fmt.Errorf(
			"unsafe Yahoo symbol for CSV batch: %q", item.Security.Symbol,
		)
	}

	if !validBatchKind(item.Kind) {
		return "", fmt.Errorf("invalid Yahoo CSV work type %q", item.Kind)
	}

	directory := filepath.Join(store.root, item.Security.Symbol)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", fmt.Errorf("create Yahoo CSV batch directory: %w", err)
	}

	path := filepath.Join(directory, batchFilename(item))

	temporary, err := os.CreateTemp(directory, ".incoming-*.csv")
	if err != nil {
		return "", fmt.Errorf("create Yahoo CSV batch: %w", err)
	}

	temporaryPath := temporary.Name()
	removeTemporary := true

	defer func() {
		if removeTemporary {
			_ = os.Remove(temporaryPath)
		}
	}()

	writer := csv.NewWriter(temporary)
	writeErr := writeBatchRows(ctx, writer, item, prices, actions)
	writer.Flush()

	writeErr = errors.Join(writeErr, writer.Error())
	if writeErr == nil {
		writeErr = temporary.Sync()
	}

	closeErr := temporary.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return "", fmt.Errorf("write Yahoo CSV batch: %w", err)
	}

	if err := os.Rename(temporaryPath, path); err != nil {
		return "", fmt.Errorf("publish Yahoo CSV batch: %w", err)
	}

	removeTemporary = false

	return path, nil
}

func writeBatchRows(ctx context.Context, writer *csv.Writer, item pricestore.WorkItem,
	prices []pricestore.Price, actions []pricestore.CorporateAction,
) error {
	if err := writer.Write(batchCSVHeader()); err != nil {
		return err
	}

	for _, price := range prices {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("write Yahoo CSV prices: %w", err)
		}

		record := []string{
			batchRecordPrice,
			item.Security.Symbol,
			price.Date.UTC().Format(dateLayout),
			"USD",
			formatOptionalPriceFloat(price.Open),
			formatFloat(price.Close),
			formatFloat(price.AdjustedClose),
			"",
			"",
			"",
			"",
			"",
			formatOptionalPriceFloat(price.High),
			formatOptionalPriceFloat(price.Low),
			formatOptionalVolume(price.Volume),
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	for _, action := range actions {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("write Yahoo CSV actions: %w", err)
		}

		record := []string{
			batchRecordAction,
			item.Security.Symbol,
			action.Date.UTC().Format(dateLayout),
			"USD",
			"",
			"",
			"",
			action.Type,
			formatOptionalFloat(action.Amount),
			formatOptionalFloat(action.Numerator),
			formatOptionalFloat(action.Denominator),
			action.SourceID,
			"", "", "",
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (store *csvBatchStore) Read(ctx context.Context, item pricestore.WorkItem, path string) (
	[]pricestore.Price, []pricestore.CorporateAction, error,
) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open Yahoo CSV batch: %w", err)
	}
	defer func() { _ = file.Close() }()

	reader := csv.NewReader(file)
	expectedHeader := batchCSVHeader()

	header, err := reader.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read Yahoo CSV batch header: %w", err)
	}

	if !equalStrings(header, expectedHeader) && !equalStrings(header, expectedHeader[:legacyBatchFields]) {
		return nil, nil, errors.New("unexpected Yahoo CSV batch header")
	}

	var (
		prices  []pricestore.Price
		actions []pricestore.CorporateAction
	)

	seenPrices := make(map[string]struct{})
	seenActions := make(map[string]struct{})

	for line := 2; ; line++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, fmt.Errorf("read Yahoo CSV batch: %w", err)
		}

		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, nil, fmt.Errorf(
				"read Yahoo CSV batch line %d: %w", line, err,
			)
		}

		if record[1] != item.Security.Symbol || record[3] != "USD" {
			return nil, nil, fmt.Errorf(
				"yahoo CSV batch identity mismatch on line %d", line,
			)
		}

		date, err := time.Parse(dateLayout, record[2])
		if err != nil {
			return nil, nil, fmt.Errorf(
				"parse Yahoo CSV batch date on line %d: %w", line, err,
			)
		}

		if date.Before(item.From) || (!item.Through.IsZero() && date.After(item.Through)) {
			return nil, nil, fmt.Errorf("date %s is outside the Yahoo CSV batch range on line %d", record[2], line)
		}

		switch record[0] {
		case batchRecordPrice:
			price, err := parseBatchPrice(record, date)
			if err != nil {
				return nil, nil, fmt.Errorf("line %d: %w", line, err)
			}

			dateKey := date.Format(dateLayout)
			if _, exists := seenPrices[dateKey]; exists {
				return nil, nil, fmt.Errorf(
					"duplicate Yahoo CSV price date %s", dateKey,
				)
			}

			seenPrices[dateKey] = struct{}{}

			prices = append(prices, price)
		case batchRecordAction:
			action, err := parseBatchAction(record, date)
			if err != nil {
				return nil, nil, fmt.Errorf("line %d: %w", line, err)
			}

			if _, exists := seenActions[action.SourceID]; exists {
				return nil, nil, fmt.Errorf(
					"duplicate Yahoo CSV action %s", action.SourceID,
				)
			}

			seenActions[action.SourceID] = struct{}{}

			actions = append(actions, action)
		default:
			return nil, nil, fmt.Errorf(
				"unknown Yahoo CSV record type %q on line %d",
				record[0], line,
			)
		}
	}

	return prices, actions, nil
}

type storedBatch struct {
	item pricestore.WorkItem
	path string
}

// Recover reconstructs a covered prefix represented by retained CSV batches.
func (store *csvBatchStore) Recover(
	ctx context.Context,
	item pricestore.WorkItem,
) (batchRecovery, error) {
	batches, err := store.list(item)
	if err != nil {
		return batchRecovery{}, err
	}

	batches = slices.DeleteFunc(batches, func(batch storedBatch) bool {
		return batch.item.Through.After(item.Through)
	})

	selected, from, through := recoveryChain(item, batches)
	data, err := store.mergeBatchRows(ctx, selected)
	data.From, data.Through = from, through

	return data, err
}

func (store *csvBatchStore) readRetainedRows(ctx context.Context, item pricestore.WorkItem) (batchRecovery, error) {
	batches, err := store.list(item)
	if err != nil {
		return batchRecovery{}, err
	}

	batches = slices.DeleteFunc(batches, func(batch storedBatch) bool {
		return batch.item.Through.Before(item.From) || batch.item.From.After(item.Through)
	})

	// As with recovery, repairs override overlapping provider observations.
	slices.SortStableFunc(batches, func(a, b storedBatch) int {
		return cmp.Or(
			cmp.Compare(reprocessOrder(a.item.Kind), reprocessOrder(b.item.Kind)),
			a.item.Through.Compare(b.item.Through),
			strings.Compare(a.path, b.path),
		)
	})

	data, err := store.mergeBatchRows(ctx, batches)
	if err != nil {
		return batchRecovery{}, err
	}

	data.Prices = slices.DeleteFunc(data.Prices, func(price pricestore.Price) bool {
		return price.Date.Before(item.From) || price.Date.After(item.Through)
	})
	data.Actions = slices.DeleteFunc(data.Actions, func(action pricestore.CorporateAction) bool {
		return action.Date.Before(item.From) || action.Date.After(item.Through)
	})

	return data, nil
}

func reprocessOrder(kind pricestore.WorkKind) int {
	if kind == pricestore.WorkRepair {
		return 1
	}

	return 0
}

func (store *csvBatchStore) list(item pricestore.WorkItem) ([]storedBatch, error) {
	directory := filepath.Join(store.root, item.Security.Symbol)

	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"read Yahoo CSV batch directory: %w", err,
		)
	}

	batches := make([]storedBatch, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		batch, ok := parseStoredBatch(item, directory, entry.Name())
		if ok {
			batches = append(batches, batch)
		}
	}

	return batches, nil
}

func (store *csvBatchStore) mergeBatchRows(ctx context.Context, selected []storedBatch) (batchRecovery, error) {
	priceByDate := make(map[string]pricestore.Price)
	actionByID := make(map[string]pricestore.CorporateAction)
	paths := make([]string, 0, len(selected))

	for _, batch := range selected {
		prices, actions, err := store.Read(ctx, batch.item, batch.path)
		if err != nil {
			return batchRecovery{}, fmt.Errorf(
				"recover Yahoo CSV batch %s: %w", batch.path, err,
			)
		}

		for _, price := range prices {
			date := price.Date.Format(dateLayout)
			prior := priceByDate[date]
			price.High = cmp.Or(price.High, prior.High)
			price.Low = cmp.Or(price.Low, prior.Low)
			price.Volume = cmp.Or(price.Volume, prior.Volume)
			priceByDate[date] = price
		}

		for _, action := range actions {
			actionByID[action.SourceID] = action
		}

		paths = append(paths, batch.path)
	}

	prices := make([]pricestore.Price, 0, len(priceByDate))
	for _, price := range priceByDate {
		prices = append(prices, price)
	}

	sort.Slice(prices, func(left, right int) bool {
		return prices[left].Date.Before(prices[right].Date)
	})

	actions := make([]pricestore.CorporateAction, 0, len(actionByID))
	for _, action := range actionByID {
		actions = append(actions, action)
	}

	sort.Slice(actions, func(left, right int) bool {
		if !actions[left].Date.Equal(actions[right].Date) {
			return actions[left].Date.Before(actions[right].Date)
		}

		return actions[left].SourceID < actions[right].SourceID
	})

	return batchRecovery{
		Prices:  prices,
		Actions: actions,
		Paths:   paths,
	}, nil
}

func parseStoredBatch(
	template pricestore.WorkItem,
	directory string,
	name string,
) (storedBatch, bool) {
	if filepath.Ext(name) != ".csv" {
		return storedBatch{}, false
	}

	parts := strings.Split(strings.TrimSuffix(name, ".csv"), "_")
	if len(parts) != 3 {
		return storedBatch{}, false
	}

	from, fromErr := time.Parse(dateLayout, parts[1])
	through, throughErr := time.Parse(dateLayout, parts[2])
	kind := pricestore.WorkKind(parts[0])

	if fromErr != nil || throughErr != nil || through.Before(from) ||
		!validBatchKind(kind) {
		return storedBatch{}, false
	}

	item := template
	item.Kind = kind
	item.From = from
	item.Through = through

	return storedBatch{item: item, path: filepath.Join(directory, name)}, true
}

func recoveryChain(
	item pricestore.WorkItem,
	batches []storedBatch,
) ([]storedBatch, time.Time, time.Time) {
	if item.Kind == pricestore.WorkIncremental {
		for _, batch := range batches {
			if batch.item.Kind == item.Kind && batch.item.From.Equal(item.From) &&
				batch.item.Through.Equal(item.Through) {
				return []storedBatch{batch}, item.From, item.Through
			}
		}

		return nil, time.Time{}, time.Time{}
	}

	baseIndex := -1

	for index, batch := range batches {
		isSnapshot := batch.item.Kind == pricestore.WorkBootstrap ||
			batch.item.Kind == pricestore.WorkReconcile
		if !isSnapshot || batch.item.From.After(item.From) {
			continue
		}

		if baseIndex == -1 ||
			batch.item.Through.After(batches[baseIndex].item.Through) {
			baseIndex = index
		}
	}

	if baseIndex == -1 {
		return nil, time.Time{}, time.Time{}
	}

	selected := []storedBatch{batches[baseIndex]}
	coveredFrom := batches[baseIndex].item.From
	coveredThrough := batches[baseIndex].item.Through

	for {
		nextIndex := -1

		for index, batch := range batches {
			if batch.item.Kind != pricestore.WorkIncremental ||
				!batch.item.Through.After(coveredThrough) ||
				batch.item.From.After(coveredThrough.AddDate(0, 0, 1)) {
				continue
			}

			if nextIndex == -1 ||
				batch.item.Through.After(batches[nextIndex].item.Through) {
				nextIndex = index
			}
		}

		if nextIndex == -1 {
			break
		}

		selected = append(selected, batches[nextIndex])
		coveredThrough = batches[nextIndex].item.Through
	}

	// Repairs are applied last so their corrected observations win when rows
	// are folded into the recovered batch.
	for _, batch := range batches {
		if batch.item.Kind == pricestore.WorkRepair &&
			!batch.item.From.Before(coveredFrom) &&
			!batch.item.Through.After(coveredThrough) {
			selected = append(selected, batch)
		}
	}

	return selected, coveredFrom, coveredThrough
}

func parseBatchPrice(record []string, date time.Time) (pricestore.Price, error) {
	if record[7] != "" || record[8] != "" || record[9] != "" ||
		record[10] != "" || record[11] != "" {
		return pricestore.Price{}, errors.New("price has action values")
	}

	closeValue, err := parseRequiredFloat("close", record[5])
	if err != nil {
		return pricestore.Price{}, err
	}

	adjustedClose, err := parseRequiredFloat("adjusted close", record[6])
	if err != nil {
		return pricestore.Price{}, err
	}

	price := pricestore.Price{
		Date:          date,
		Close:         closeValue,
		AdjustedClose: adjustedClose,
	}
	if err := parseOptionalPriceFloat("open", record[4], &price.Open); err != nil {
		return pricestore.Price{}, err
	}

	if len(record) == legacyBatchFields {
		return price, nil
	}

	if err := parseOptionalPriceFloat("high", record[legacyBatchFields], &price.High); err != nil {
		return pricestore.Price{}, err
	}

	if err := parseOptionalPriceFloat("low", record[legacyBatchFields+1], &price.Low); err != nil {
		return pricestore.Price{}, err
	}

	if field := record[legacyBatchFields+2]; field != "" {
		value, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return pricestore.Price{}, fmt.Errorf("parse volume: %w", err)
		}

		price.Volume = &value
	}

	return price, nil
}

func parseBatchAction(record []string, date time.Time) (pricestore.CorporateAction, error) {
	if record[4] != "" || record[5] != "" || record[6] != "" {
		return pricestore.CorporateAction{}, errors.New(
			"corporate action has price values",
		)
	}

	for _, value := range record[legacyBatchFields:] {
		if value != "" {
			return pricestore.CorporateAction{}, errors.New("corporate action has bar values")
		}
	}

	if record[11] == "" {
		return pricestore.CorporateAction{}, errors.New(
			"corporate action has no source ID",
		)
	}

	action := pricestore.CorporateAction{
		SourceID: record[11],
		Date:     date,
		Type:     record[7],
	}

	var err error

	switch action.Type {
	case "dividend":
		action.Amount, err = parseRequiredFloat("dividend amount", record[8])
		if err == nil && (record[9] != "" || record[10] != "") {
			err = errors.New("dividend has split values")
		}
	case "split":
		if record[8] != "" {
			err = errors.New("split has a dividend amount")

			break
		}

		action.Numerator, err = parseRequiredFloat("split numerator", record[9])
		if err == nil {
			action.Denominator, err = parseRequiredFloat(
				"split denominator", record[10],
			)
		}
	default:
		err = fmt.Errorf("unknown corporate action type %q", action.Type)
	}

	if err != nil {
		return pricestore.CorporateAction{}, err
	}

	return action, nil
}

func parseRequiredFloat(name, value string) (float64, error) {
	if value == "" {
		return 0, fmt.Errorf("missing %s", name)
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}

	return parsed, nil
}

func parseOptionalPriceFloat(name, value string, target **float64) error {
	if value == "" {
		return nil
	}

	parsed, err := parseRequiredFloat(name, value)
	if err != nil {
		return err
	}

	*target = &parsed

	return nil
}

const legacyBatchFields = 12

func batchCSVHeader() []string {
	return []string{
		"record_type",
		"symbol",
		"date",
		"currency",
		"open",
		"close",
		"adjusted_close",
		"action_type",
		"amount",
		"numerator",
		"denominator",
		"source_id",
		"high",
		"low",
		"volume",
	}
}

func formatOptionalVolume(value *int64) string {
	if value == nil {
		return ""
	}

	return strconv.FormatInt(*value, 10)
}

func batchFilename(item pricestore.WorkItem) string {
	return fmt.Sprintf(
		"%s_%s_%s.csv", item.Kind,
		item.From.UTC().Format(dateLayout),
		item.Through.UTC().Format(dateLayout),
	)
}

func validBatchKind(kind pricestore.WorkKind) bool {
	switch kind {
	case pricestore.WorkBootstrap,
		pricestore.WorkIncremental,
		pricestore.WorkReconcile,
		pricestore.WorkRepair:
		return true
	default:
		return false
	}
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func formatOptionalPriceFloat(value *float64) string {
	if value == nil {
		return ""
	}

	return formatFloat(*value)
}

func formatOptionalFloat(value float64) string {
	if value == 0 {
		return ""
	}

	return formatFloat(value)
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}

	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}

	return true
}
