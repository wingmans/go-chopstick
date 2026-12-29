package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"wingmans/chopstick/internal/edgar/parser"
)

func reuseSubmission(ctx context.Context, source string, cfg ProcessingConfig,
	identity parser.ParsedFiling, result ProcessingResult,
) (ProcessingResult, error) {
	if !cfg.Noop {
		matches, err := parser.SourceFingerprintMatches(ctx, source)
		if err != nil {
			return result, err
		}

		if matches {
			materialized, err := hasReusableFilingView(ctx, cfg, identity.Metadata.CIK, identity.Metadata.Accession)
			if err != nil {
				return result, err
			}

			if materialized {
				result.Action = ActionReused

				return result, nil
			}
		}
	}

	stored, reusable, err := loadReusableFiling(ctx, result.Path, source, identity)
	if err != nil || !reusable {
		return result, err
	}

	result.Filing = &stored
	if cfg.Noop {
		result.Action = ActionReused

		return result, nil
	}

	materialized, err := hasReusableFilingView(ctx, cfg, stored.Metadata.CIK, stored.Metadata.Accession)
	if err != nil {
		return result, err
	}

	if !materialized {
		if err := saveViews(ctx, cfg, &stored); err != nil {
			return result, err
		}
	}

	result.Action = ActionReused

	return result, nil
}

func hasReusableFilingView(ctx context.Context, cfg ProcessingConfig,
	cik, accession string,
) (bool, error) {
	store, closeStore, err := getAnalysisStore(ctx, cfg)
	if err != nil {
		return false, err
	}
	defer closeStore()

	exists, err := store.HasReusableFilingView(ctx, cik, accession)
	if err != nil {
		return false, fmt.Errorf("check filing view: %w", err)
	}

	return exists, nil
}

func loadReusableFiling(ctx context.Context, destination, source string,
	identity parser.ParsedFiling,
) (parser.ParsedFiling, bool, error) {
	var missing parser.ParsedFiling

	matches, err := parser.SourceFingerprintMatches(ctx, source)
	if err != nil {
		return missing, false, err
	}

	if !matches {
		return missing, false, nil
	}

	filing, err := parser.LoadParsedFiling(destination)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return missing, false, err
		}

		return missing, false, nil // Missing, damaged, and old-schema results are rebuilt.
	}

	if filing.ParserVersion != parser.ParserVersion {
		return missing, false, nil
	}

	metadata := identity.Metadata
	if filing.Metadata.Accession != metadata.Accession || filing.Metadata.CIK != metadata.CIK || filing.Metadata.FormType != metadata.FormType {
		return missing, false, nil
	}

	if filing.SourceBase != identity.SourceBase || filing.SourcePath != identity.SourcePath {
		return missing, false, nil
	}

	switch filing.Status {
	case parser.ParseComplete, parser.ParseNoXBRL, parser.ParsePartial, parser.ParseUnsupported:
	default:
		return missing, false, nil
	}

	return *filing, true, nil
}

func setSourceReference(filing *parser.ParsedFiling, path, root string) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	filing.SourceBase, filing.SourcePath = "absolute", absolute

	if root == "" {
		return nil
	}

	base, err := filepath.Abs(root)
	if err != nil {
		return err
	}

	relative, err := filepath.Rel(base, absolute)
	if err != nil {
		return err
	}

	if filepath.IsLocal(relative) {
		filing.SourceBase, filing.SourcePath = "filings", filepath.ToSlash(relative)
	}

	return nil
}
