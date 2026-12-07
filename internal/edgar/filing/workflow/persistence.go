package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	filingview "wingman.com/chopstick/internal/edgar/filing"
	dividendview "wingman.com/chopstick/internal/edgar/filing/dividend"
	filingnormalize "wingman.com/chopstick/internal/edgar/filing/normalize"
	filingstore "wingman.com/chopstick/internal/edgar/filing/store"
	"wingman.com/chopstick/internal/edgar/parser"
)

func persistSubmission(ctx context.Context, source string, cfg ProcessingConfig,
	filing *parser.ParsedFiling,
) (string, error) {
	path, err := parser.SaveParsedFiling(cfg.Directory, filing)
	if err != nil {
		return path, err
	}

	if err := parser.WriteSourceFingerprint(source); err != nil {
		return path, err
	}

	return path, saveViews(ctx, cfg, filing)
}

func saveViews(ctx context.Context, cfg ProcessingConfig, filing *parser.ParsedFiling) error {
	if !cfg.SkipDividendView {
		if err := updateDividendView(ctx, cfg, filing); err != nil {
			return err
		}
	}

	return saveFilingView(ctx, cfg, filing)
}

func updateDividendView(ctx context.Context, cfg ProcessingConfig, filing *parser.ParsedFiling) error {
	store, closeStore, err := getAnalysisStore(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeStore()

	view, err := store.LoadDividendView(ctx, filing.Metadata.CIK)
	if errors.Is(err, os.ErrNotExist) {
		view = dividendview.View{}
	} else if err != nil {
		return fmt.Errorf("load dividend view for %s: %w", filing.Metadata.CIK, err)
	}

	view, err = dividendview.ReplaceFilingContribution(ctx, view, cfg.Directory,
		cfg.FilingsDirectory, filing)
	if err != nil {
		return fmt.Errorf("build dividend view for %s: %w", filing.Metadata.CIK, err)
	}

	if err := store.SaveDividendView(ctx, view); err != nil {
		return fmt.Errorf("save dividend view for %s: %w", filing.Metadata.CIK, err)
	}

	if _, err := dividendview.Save(cfg.Directory, view); err != nil {
		return fmt.Errorf("write dividend compatibility view for %s: %w", filing.Metadata.CIK, err)
	}

	return nil
}

func saveFilingView(ctx context.Context, cfg ProcessingConfig, filing *parser.ParsedFiling) error {
	view, err := filingnormalize.Build(filing)
	if err != nil {
		return fmt.Errorf("build filing view: %w", err)
	}

	if _, err := filingview.Save(cfg.Directory, view); err != nil {
		return fmt.Errorf("write filing view: %w", err)
	}

	store, closeStore, err := getAnalysisStore(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeStore()

	if err := store.SaveFilingView(ctx, view); err != nil {
		return fmt.Errorf("save filing view: %w", err)
	}

	return nil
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
