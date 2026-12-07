package workflow

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"wingman.com/chopstick/internal/platform/ctxlog"
)

const (
	maxFailureClasses  = 10
	maxFailureExamples = 5
)

func logProcessing(ctx context.Context, source string, result ProcessingResult, cfg ProcessingConfig, started time.Time) {
	logger := ctxlog.FromContext(ctx)

	level := slog.LevelDebug
	if cfg.Noop {
		level = slog.LevelInfo
	}

	location := "local"
	if result.Action == ActionReused {
		location = "cache"
	}

	logger.Log(ctx, level, "EDGAR processing decision", "source", location, "path", source,
		"filename", filepath.Base(source), "parsed_path", result.Path, "action", result.Action,
		"form_type", cfg.FormType,
		"noop", cfg.Noop, "duration_ms", time.Since(started).Milliseconds())

	if result.Filing == nil {
		return
	}

	for _, diagnostic := range result.Filing.Diagnostics {
		logger.Warn("submission diagnostic", "accession", result.Filing.AccessionNumber(),
			"code", diagnostic.Code, "document", diagnostic.Document, "detail", diagnostic.Message)
	}
}

type ProcessingSummary struct {
	Selected  int
	Processed int
	Reused    int
	Planned   int
	Failed    int
	failures  map[string]int
	examples  []string
	other     int
}

func (s *ProcessingSummary) record(ctx context.Context, path string, result ProcessingResult, err error) {
	s.Selected++

	switch result.Action {
	case ActionProcessed:
		s.Processed++
	case ActionReused:
		s.Reused++
	case ActionPlanned:
		s.Planned++
	}

	if err != nil {
		s.Failed++
		if s.failures == nil {
			s.failures = make(map[string]int)
		}

		failure := boundedFailure(err.Error())
		if _, ok := s.failures[failure]; ok {
			s.failures[failure]++
		} else if len(s.failures) < maxFailureClasses {
			s.failures[failure] = 1
		} else {
			s.other++
		}

		if len(s.examples) < maxFailureExamples {
			s.examples = append(s.examples, fmt.Sprintf("%s: %s", path, failure))
		}

		ctxlog.FromContext(ctx).Error("filing processing failed", "path", path, "error", err)
	}
}

func boundedFailure(message string) string {
	const maxFailureText = 512

	if len(message) <= maxFailureText {
		return message
	}

	return message[:maxFailureText] + "..."
}

func (s *ProcessingSummary) log(ctx context.Context, noop bool) {
	ctxlog.FromContext(ctx).Info("EDGAR processing summary", "selected", s.Selected, "processed", s.Processed,
		"reused", s.Reused, "planned", s.Planned, "failed", s.Failed, "noop", noop)
}

func (s *ProcessingSummary) failure() error {
	if s.Failed > 0 {
		classes := make([]string, 0, len(s.failures))
		for failure, count := range s.failures {
			classes = append(classes, fmt.Sprintf("%d x %s", count, failure))
		}

		sort.Strings(classes)

		if s.other > 0 {
			classes = append(classes, fmt.Sprintf("%d x other failures", s.other))
		}

		message := fmt.Sprintf("%d filing(s) failed processing; %d failure class(es): %s",
			s.Failed, len(classes), strings.Join(classes, "; "))
		if len(s.examples) > 0 {
			message += "; examples: " + strings.Join(s.examples, " | ")
		}

		return errors.New(message)
	}

	return nil
}
