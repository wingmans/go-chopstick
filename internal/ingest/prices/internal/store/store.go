// Package store persists market prices, corporate actions, and the
// operational state needed to incrementally update them.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/internal/ingest/prices/internal/store/dbgen"
	"wingmans/chopstick/internal/platform/sqlite"
)

const dateLayout = "2006-01-02"

// WorkKind identifies why a security needs to be fetched.
type WorkKind string

const (
	// WorkBootstrap loads all available history for a security without prices.
	WorkBootstrap WorkKind = "bootstrap"
	// WorkIncremental advances a security beyond its coverage watermark.
	WorkIncremental WorkKind = "incremental"
	// WorkReconcile refreshes history after a corporate action changed.
	WorkReconcile WorkKind = "reconcile"
	// WorkRepair fills an explicitly identified historical gap.
	WorkRepair WorkKind = "repair"
)

// Security identifies a provider symbol. Price-only benchmarks have no issuer CIK.
type Security struct {
	CIK    string
	Symbol string
	Name   string
}

// Price is one daily provider observation.
type Price struct {
	Date          time.Time
	Open          *float64
	High          *float64
	Low           *float64
	Volume        *int64
	Close         float64
	AdjustedClose float64
}

// CorporateAction is one provider dividend or split event.
type CorporateAction struct {
	SourceID    string
	Date        time.Time
	Type        string
	Amount      float64
	Numerator   float64
	Denominator float64
}

// WorkItem describes one independently retryable provider request.
type WorkItem struct {
	Provider     string
	Security     Security
	Kind         WorkKind
	From         time.Time
	Through      time.Time
	EligibleAt   time.Time
	LeaseUntil   time.Time
	FailureCount int
	LastError    string
}

// Store is an unpartitioned SQLite market-data store.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
}

// SyncState reports stored coverage, pending repairs, and the last attempt.
type SyncState struct {
	HasPrices              bool
	BootstrapComplete      bool
	CoveredFrom            string
	CoveredThrough         string
	ObservedThrough        string
	ReconciliationRequired bool
	NextAttempt            time.Time
	LeaseUntil             time.Time
	FailureCount           int
	LastError              string
	RepairPending          bool
	RepairFrom             string
	RepairThrough          string
}

// Initialize prepares the market database for use by setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, _, err := sqlite.Initialize(ctx, path, "market", marketSchema)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens a provisioned market database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens a provisioned market database for inspection.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("prepare market queries: %w", err)
	}

	return &Store{db: db, queries: queries}, nil
}

// Close releases the database connection.
func (store *Store) Close() error {
	return errors.Join(store.queries.Close(), store.db.Close())
}

// RegisterSecurities upserts the current provider mappings from a manifest.
func (store *Store) RegisterSecurities(ctx context.Context, provider string, securities []Security, now time.Time) error {
	return store.register(ctx, provider, securities, now, nil)
}

// RegistrationConflicts checks the same issuer constraint as RegisterSecurity
// without registering symbols or opening a write transaction.
func (store *Store) RegistrationConflicts(ctx context.Context, provider string, securities []Security) ([]string, error) {
	rows, err := store.queries.ListSecurityIssuers(ctx, provider)
	if err != nil {
		return nil, err
	}

	issuers := make(map[string]string, len(rows))
	for _, row := range rows {
		issuers[row.Symbol] = row.CIK
	}

	var skipped []string

	for _, security := range securities {
		if cik, ok := issuers[security.Symbol]; ok && cik != security.CIK {
			skipped = append(skipped, security.Symbol)
		}
	}

	return skipped, nil
}

// RegisterForSync reports conflicting symbols without changing their issuer.
func (store *Store) RegisterForSync(ctx context.Context, provider string, securities []Security, now time.Time) ([]string, error) {
	var skipped []string

	err := store.register(ctx, provider, securities, now, &skipped)

	return skipped, err
}

// Claim obtains a temporary lease for one work item.
func (store *Store) Claim(ctx context.Context, item WorkItem, now time.Time, leaseUntil time.Time) (bool, error) {
	rows, err := store.queries.ClaimWork(ctx, dbgen.ClaimWorkParams{
		Provider:       item.Provider,
		Symbol:         item.Security.Symbol,
		LeaseExpiresAt: validString(formatTime(leaseUntil)),
		UpdatedAt:      formatTime(now),
	})
	if err != nil {
		return false, fmt.Errorf("claim %s work for %s: %w", item.Kind,
			item.Security.Symbol, err)
	}

	return rows == 1, nil
}

// SaveSyncResult atomically upserts one work result and advances its sync state.
func (store *Store) SaveSyncResult(ctx context.Context, item WorkItem, prices []Price, actions []CorporateAction, now time.Time) (bool, error) {
	if err := validateBatch(item, prices, actions); err != nil {
		return false, err
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin market data transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := store.queries.WithTx(tx)

	actionsChanged, err := saveBatchRows(ctx, queries, item, prices, actions, now)
	if err != nil {
		return false, err
	}

	observedFrom, observedThrough := priceBounds(prices)
	coveredFrom := coverageStart(item)
	reconciliationRequired := actionsChanged &&
		item.Kind != WorkBootstrap && item.Kind != WorkReconcile

	if err := queries.AdvanceSyncState(ctx, dbgen.AdvanceSyncStateParams{
		Provider:                 item.Provider,
		Symbol:                   item.Security.Symbol,
		CoveredFrom:              coveredFrom,
		CoveredThrough:           validString(formatDate(item.Through)),
		ObservedFrom:             nullDate(observedFrom),
		ObservedThrough:          nullDate(observedThrough),
		IsReconciliationRequired: int64(boolInt(reconciliationRequired)),
		UpdatedAt:                formatTime(now),
	}); err != nil {
		return false, fmt.Errorf("advance sync state for %s: %w",
			item.Security.Symbol, err)
	}

	if item.Kind == WorkReconcile {
		if err := queries.ClearReconciliation(
			ctx,
			dbgen.ClearReconciliationParams{
				Provider: item.Provider,
				Symbol:   item.Security.Symbol,
			},
		); err != nil {
			return false, fmt.Errorf("complete reconciliation for %s: %w",
				item.Security.Symbol, err)
		}
	}

	switch item.Kind {
	case WorkRepair:
		from, through := formatDate(item.From), formatDate(item.Through)

		rows, err := queries.CompleteRepair(ctx, dbgen.CompleteRepairParams{
			CompletedAt: validString(formatTime(now)),
			Provider:    item.Provider,
			Symbol:      item.Security.Symbol,
			FromDate:    from,
			ThroughDate: through,
		})
		if err == nil && rows == 0 {
			err = os.ErrNotExist
		}

		if err != nil {
			return false, fmt.Errorf("complete %s/%s repair from %s through %s: %w",
				item.Provider, item.Security.Symbol, from, through, err)
		}
	case WorkBootstrap, WorkReconcile:
		if err := queries.CompleteCoveredRepairs(
			ctx,
			dbgen.CompleteCoveredRepairsParams{
				CompletedAt: validString(formatTime(now)),
				Provider:    item.Provider,
				Symbol:      item.Security.Symbol,
				FromDate:    formatDate(item.From),
				ThroughDate: formatDate(item.Through),
			},
		); err != nil {
			return false, fmt.Errorf("complete covered repairs for %s: %w",
				item.Security.Symbol, err)
		}
	case WorkIncremental:
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit market data for %s: %w",
			item.Security.Symbol, err)
	}

	return actionsChanged, nil
}

// UpsertRetainedRows writes retained prices and actions, preserving coverage.
func (store *Store) UpsertRetainedRows(ctx context.Context, item WorkItem, prices []Price, actions []CorporateAction, now time.Time) error {
	if err := validateBatch(item, prices, actions); err != nil {
		return err
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin market reprocess transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := store.queries.WithTx(tx)

	leaseExpiresAt, err := queries.GetLeaseExpiresAt(ctx, dbgen.GetLeaseExpiresAtParams{
		Provider: item.Provider, Symbol: item.Security.Symbol,
	})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect price sync state: %w", err)
	}

	if parseOptionalTime(leaseExpiresAt.String).After(now) {
		return fmt.Errorf("price work for %s is already in progress", item.Security.Symbol)
	}

	item.Kind = ""
	if _, err := saveBatchRows(ctx, queries, item, prices, actions, now); err != nil {
		return err
	}

	return tx.Commit()
}

func saveBatchRows(ctx context.Context, queries *dbgen.Queries, item WorkItem,
	prices []Price, actions []CorporateAction, now time.Time,
) (bool, error) {
	for _, price := range prices {
		if err := savePrice(ctx, queries, item, price, now); err != nil {
			return false, fmt.Errorf("upsert price for %s: %w", item.Security.Symbol, err)
		}
	}

	return saveActions(ctx, queries, item, actions, now)
}

func savePrice(ctx context.Context, queries *dbgen.Queries, item WorkItem, price Price, now time.Time) error {
	var volume sql.NullInt64
	if price.Volume != nil {
		volume = sql.NullInt64{Int64: *price.Volume, Valid: true}
	}

	return queries.UpsertPrice(ctx, dbgen.UpsertPriceParams{
		Provider: item.Provider, Symbol: item.Security.Symbol, ObservationDate: formatDate(price.Date),
		Open: nullablePrice(price.Open), High: nullablePrice(price.High), Low: nullablePrice(price.Low),
		Close: price.Close, AdjustedClose: price.AdjustedClose, Volume: volume, UpdatedAt: formatTime(now),
	})
}

func saveActions(
	ctx context.Context,
	queries *dbgen.Queries,
	item WorkItem,
	actions []CorporateAction,
	now time.Time,
) (bool, error) {
	if item.Kind == WorkBootstrap || item.Kind == WorkReconcile {
		if err := queries.DeleteActions(ctx, dbgen.DeleteActionsParams{
			Provider: item.Provider,
			Symbol:   item.Security.Symbol,
		}); err != nil {
			return false, fmt.Errorf("replace actions for %s: %w",
				item.Security.Symbol, err)
		}
	}

	changed := false

	for _, action := range actions {
		actionChanged, err := actionDiffers(ctx, queries, item, action)
		if err != nil {
			return false, err
		}

		changed = changed || actionChanged

		var reconciledAt sql.NullString
		if item.Kind == WorkBootstrap || item.Kind == WorkReconcile {
			reconciledAt = validString(formatTime(now))
		}

		if err := queries.UpsertAction(ctx, dbgen.UpsertActionParams{
			Provider:     item.Provider,
			Symbol:       item.Security.Symbol,
			SourceID:     action.SourceID,
			ActionDate:   formatDate(action.Date),
			ActionType:   action.Type,
			Amount:       nullableNumber(action.Amount),
			Numerator:    nullableNumber(action.Numerator),
			Denominator:  nullableNumber(action.Denominator),
			ReconciledAt: reconciledAt,
			UpdatedAt:    formatTime(now),
		}); err != nil {
			return false, fmt.Errorf("upsert action for %s: %w",
				item.Security.Symbol, err)
		}
	}

	return changed, nil
}

func actionDiffers(
	ctx context.Context,
	queries *dbgen.Queries,
	item WorkItem,
	action CorporateAction,
) (bool, error) {
	stored, err := queries.GetActionBySourceID(ctx, dbgen.GetActionBySourceIDParams{
		Provider: item.Provider,
		Symbol:   item.Security.Symbol,
		SourceID: action.SourceID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}

	if err != nil {
		return false, fmt.Errorf("inspect action for %s: %w",
			item.Security.Symbol, err)
	}

	return stored.ActionDate != formatDate(action.Date) ||
		stored.ActionType != action.Type ||
		!sameNumber(stored.Amount, action.Amount) ||
		!sameNumber(stored.Numerator, action.Numerator) ||
		!sameNumber(stored.Denominator, action.Denominator), nil
}

// RecordWorkFailure records a retryable work failure and releases its lease.
func (store *Store) RecordWorkFailure(
	ctx context.Context,
	item WorkItem,
	workErr error,
	now, nextAttempt time.Time,
) error {
	message := workErr.Error()
	if len(message) > 1000 {
		message = message[:1000]
	}

	err := store.queries.RecordFailure(ctx, dbgen.RecordFailureParams{
		Provider:      item.Provider,
		Symbol:        item.Security.Symbol,
		NextAttemptAt: validString(formatTime(nextAttempt)),
		FailureCount:  int64(item.FailureCount + 1),
		LastError:     validString(message),
		UpdatedAt:     formatTime(now),
	})
	if err != nil {
		return fmt.Errorf("record failure for %s: %w", item.Security.Symbol, err)
	}

	return nil
}

// QueueRepair records a historical range for future repair work.
func (store *Store) QueueRepair(ctx context.Context, provider string, security Security, from time.Time, through time.Time, now time.Time) error {
	if through.Before(from) {
		return errors.New("repair target precedes repair start")
	}

	err := store.queries.QueueRepair(ctx, dbgen.QueueRepairParams{
		Provider:    provider,
		Symbol:      security.Symbol,
		FromDate:    formatDate(from),
		ThroughDate: formatDate(through),
		CreatedAt:   formatTime(now),
	})
	if err != nil {
		return fmt.Errorf("queue repair for %s: %w", security.Symbol, err)
	}

	return nil
}

// ReadSyncState reads the recorded progress for a provider symbol.
func (store *Store) ReadSyncState(ctx context.Context, provider, symbol string) (SyncState, error) {
	stored, err := store.queries.GetSyncState(ctx, dbgen.GetSyncStateParams{
		Provider: provider, Symbol: symbol,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return SyncState{}, nil
	}

	if err != nil {
		return SyncState{}, fmt.Errorf("load market sync state: %w", err)
	}

	return SyncState{
		HasPrices:              stored.HasPrices,
		BootstrapComplete:      stored.IsBootstrapComplete != 0,
		CoveredFrom:            stored.CoveredFrom.String,
		CoveredThrough:         stored.CoveredThrough.String,
		ObservedThrough:        stored.ObservedThrough.String,
		ReconciliationRequired: stored.IsReconciliationRequired != 0,
		NextAttempt:            parseOptionalTime(stored.NextAttemptAt.String),
		LeaseUntil:             parseOptionalTime(stored.LeaseExpiresAt.String),
		FailureCount:           int(stored.FailureCount),
		LastError:              stored.LastError.String,
		RepairPending:          stored.RepairFrom.Valid,
		RepairFrom:             stored.RepairFrom.String,
		RepairThrough:          stored.RepairThrough.String,
	}, nil
}

func (store *Store) register(ctx context.Context, provider string, securities []Security, now time.Time, skipped *[]string) error {
	if provider == "" {
		return errors.New("market provider is required")
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin security registration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := store.queries.WithTx(tx)

	for _, security := range securities {
		if err := validateSecurity(security); err != nil {
			return err
		}

		rows, err := queries.RegisterSecurity(
			ctx,
			dbgen.RegisterSecurityParams{
				Provider:  provider,
				Symbol:    security.Symbol,
				CIK:       security.CIK,
				Name:      security.Name,
				UpdatedAt: formatTime(now),
			},
		)
		if err != nil {
			return fmt.Errorf("register security %s: %w", security.Symbol, err)
		}

		if rows == 0 {
			if skipped == nil {
				return fmt.Errorf("conflicting stored CIK for %s", security.Symbol)
			}

			*skipped = append(*skipped, security.Symbol)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit security registration: %w", err)
	}

	return nil
}

func validateSecurity(security Security) error {
	if strings.TrimSpace(security.Symbol) == "" || strings.TrimSpace(security.Name) == "" {
		return errors.New("security symbol and name are required")
	}

	benchmark := strings.HasPrefix(security.Symbol, "^") || security.Symbol == "IWB" || security.Symbol == "SMMD"
	if !benchmark && strings.TrimSpace(security.CIK) == "" {
		return errors.New("issuer CIK is required")
	}

	return nil
}

func validateBatch(item WorkItem, prices []Price, actions []CorporateAction) error {
	fromDate := formatDate(item.From)
	throughDate := formatDate(item.Through)

	for _, price := range prices {
		priceDate := formatDate(price.Date)
		if priceDate < fromDate || priceDate > throughDate {
			return fmt.Errorf("price date %s is outside work range",
				priceDate)
		}

		if !price.Valid() {
			return fmt.Errorf("invalid price on %s", formatDate(price.Date))
		}
	}

	for _, action := range actions {
		if action.SourceID == "" ||
			(action.Type != "dividend" && action.Type != "split") {
			return errors.New("invalid corporate action identity or type")
		}

		switch action.Type {
		case "dividend":
			if !positiveFinite(action.Amount) || action.Numerator != 0 ||
				action.Denominator != 0 {
				return errors.New("invalid dividend values")
			}
		case "split":
			if !positiveFinite(action.Numerator) ||
				!positiveFinite(action.Denominator) || action.Amount != 0 {
				return errors.New("invalid split values")
			}
		}

		actionDate := formatDate(action.Date)
		if actionDate < fromDate || actionDate > throughDate {
			return fmt.Errorf("action date %s is outside work range",
				actionDate)
		}
	}

	return nil
}

// Valid checks the available fields of a daily observation.
func (price Price) Valid() bool {
	if !positiveFinite(price.Close) || !positiveFinite(price.AdjustedClose) ||
		price.Open != nil && !positiveFinite(*price.Open) || price.Volume != nil && *price.Volume < 0 {
		return false
	}

	low, high := price.Close, price.Close
	if price.Open != nil {
		low, high = min(low, *price.Open), max(high, *price.Open)
	}

	return (price.Low == nil || positiveFinite(*price.Low) && *price.Low <= low) &&
		(price.High == nil || positiveFinite(*price.High) && *price.High >= high)
}

func positiveFinite(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func priceBounds(prices []Price) (time.Time, time.Time) {
	var first, last time.Time

	for _, price := range prices {
		if first.IsZero() || price.Date.Before(first) {
			first = price.Date
		}

		if last.IsZero() || price.Date.After(last) {
			last = price.Date
		}
	}

	return first, last
}

func coverageStart(item WorkItem) sql.NullString {
	if item.Kind == WorkBootstrap || item.Kind == WorkReconcile {
		return validString(formatDate(item.From))
	}

	return sql.NullString{}
}

func nullableNumber(value float64) sql.NullFloat64 {
	if value == 0 {
		return sql.NullFloat64{}
	}

	return sql.NullFloat64{Float64: value, Valid: true}
}

func sameNumber(stored sql.NullFloat64, value float64) bool {
	if value == 0 {
		return !stored.Valid
	}

	return stored.Valid && stored.Float64 == value
}

func nullDate(value time.Time) sql.NullString {
	if value.IsZero() {
		return sql.NullString{}
	}

	return validString(formatDate(value))
}

func nullablePrice(value *float64) sql.NullFloat64 {
	if value == nil {
		return sql.NullFloat64{}
	}

	return sql.NullFloat64{Float64: *value, Valid: true}
}

func validString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: true}
}

func boolInt(value bool) int {
	if value {
		return 1
	}

	return 0
}

func formatDate(value time.Time) string {
	return value.UTC().Format(dateLayout)
}

func formatTime(value time.Time) string {
	return value.UTC().Format(sqlite.TimestampLayout)
}

func parseOptionalTime(value string) time.Time {
	parsed, _ := sqlite.ParseTimestamp(value)

	return parsed
}
