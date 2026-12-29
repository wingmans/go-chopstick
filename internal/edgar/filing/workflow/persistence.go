package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"wingmans/chopstick/internal/edgar/parser"

	filingview "wingmans/chopstick/internal/edgar/filing"
	dividendview "wingmans/chopstick/internal/edgar/filing/dividend"
	filingnormalize "wingmans/chopstick/internal/edgar/filing/normalize"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

func persistSubmission(ctx context.Context, source string, cfg ProcessingConfig,
	filing *parser.ParsedFiling,
) (string, error) {
	// A prior projection must not authorize reuse during a replacement,
	// even when forced processing leaves the source bytes unchanged.
	if err := os.Remove(parser.FingerprintPath(source)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("invalidate source fingerprint: %w", err)
	}

	path, err := parser.SaveParsedFiling(cfg.Directory, filing)
	if err != nil {
		return path, err
	}

	if err := saveViews(ctx, cfg, filing); err != nil {
		return path, err
	}

	return path, parser.WriteSourceFingerprint(source)
}

func saveViews(ctx context.Context, cfg ProcessingConfig, filing *parser.ParsedFiling) error {
	view, err := filingnormalize.Build(filing)
	if err != nil {
		return fmt.Errorf("build filing view: %w", err)
	}

	store, closeStore, err := getAnalysisStore(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeStore()

	var dividends *dividendview.View

	if !cfg.SkipDividendView {
		built, err := buildDividendView(ctx, store, cfg, filing)
		if err != nil {
			return err
		}

		dividends = &built
	}

	// Write JSON before the filing becomes eligible for SQLite-based reuse.
	if _, err := filingview.Save(cfg.Directory, view); err != nil {
		return fmt.Errorf("write filing view: %w", err)
	}

	if dividends != nil {
		if _, err := dividendview.Save(cfg.Directory, *dividends); err != nil {
			return fmt.Errorf("write dividend compatibility view for %s: %w", filing.Metadata.CIK, err)
		}
	}

	return store.SaveViews(ctx, view, dividends)
}

func buildDividendView(ctx context.Context, store *filingstore.Store, cfg ProcessingConfig,
	filing *parser.ParsedFiling,
) (dividendview.View, error) {
	view, err := store.LoadDividendView(ctx, filing.Metadata.CIK)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return dividendview.View{}, fmt.Errorf("load dividend view for %s: %w", filing.Metadata.CIK, err)
	}

	view, err = dividendview.ReplaceFilingContribution(ctx, view, cfg.Directory,
		cfg.FilingsDirectory, filing)
	if err != nil {
		return dividendview.View{}, fmt.Errorf("build dividend view for %s: %w", filing.Metadata.CIK, err)
	}

	return view, nil
}

func getAnalysisStore(ctx context.Context, cfg ProcessingConfig) (*filingstore.Store, func(), error) {
	if cfg.AnalysisStore != nil {
		return cfg.AnalysisStore, func() {}, nil
	}

	path := cfg.AnalysisDBPath
	if path == "" {
		path = filepath.Join(filepath.Dir(cfg.Directory), "analysis.db")
	}

	store, err := filingstore.OpenExisting(ctx, path)
	if err != nil {
		return nil, nil, filingstore.SetupError(path, err)
	}

	return store, func() { _ = store.Close() }, nil
}

func attachAnalysisStore(ctx context.Context, cfg ProcessingConfig) (ProcessingConfig, func(), error) {
	if cfg.Noop || cfg.AnalysisStore != nil {
		return cfg, func() {}, nil
	}

	store, closeStore, err := getAnalysisStore(ctx, cfg)
	if err != nil {
		return cfg, nil, err
	}

	cfg.AnalysisStore = store

	return cfg, closeStore, nil
}
