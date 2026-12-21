package edgar

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"

	"github.com/nats-io/nats.go"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

// SelectionConfig defines the intentionally small automatic processing scope.
type SelectionConfig struct {
	SetName   string
	CIKs      []string
	FormTypes []string
	Drain     bool
}

// Select observes every discovery and publishes one durable decision. Selected
// decisions are the only input consumed by the download worker.
// RunSelection decides which discovered filings enter the core pipeline.
func RunSelection(ctx context.Context, bus *events.NATS, cfg SelectionConfig,
	logger *slog.Logger,
) error {
	subscription, err := events.Subscribe(bus, events.DiscoverySubject+".>",
		events.SelectionDurable)
	if err != nil {
		return err
	}

	ciks := make(map[string]struct{}, len(cfg.CIKs))
	for _, cik := range cfg.CIKs {
		normalized, normalizeErr := constituents.NormalizeCIK(cik)
		if normalizeErr != nil {
			return normalizeErr
		}

		ciks[normalized] = struct{}{}
	}

	forms := make(map[string]struct{}, len(cfg.FormTypes))
	for _, form := range cfg.FormTypes {
		forms[strings.ToUpper(strings.TrimSpace(form))] = struct{}{}
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Stage: "selection", Drain: cfg.Drain, MaxAttempts: 1,
		MinFilingYear: sec.EarliestPipelineYear,
	},
		func(message *nats.Msg, event events.Event) (string, error) {
			selected, reason := selectionDecision(event, cfg.SetName, ciks,
				forms)
			logger.Debug("filing selection decided",
				"accession", event.AccessionNumber,
				"form_type", event.FormType,
				"selected", selected, "reason", reason)

			if !selected {
				return "rejected", message.Ack()
			}

			if event.SelectionMode == "" {
				event.SelectionMode = "automatic"
			}

			event.EventID = "filing.selection:" + event.AccessionNumber

			payload, err := json.Marshal(event)
			if err != nil {
				return "", err
			}

			target := events.SelectedSubject
			if historicalOwnership(event) {
				target = events.OwnershipHistorySubject
			}

			subject := events.SubjectFor(target, event.FormType)
			if err := bus.Publish(ctx, subject, event.EventID, payload); err != nil {
				return "", err
			}

			return "selected", message.Ack()
		})
}

func selectionDecision(event events.Event, setName string,
	ciks, forms map[string]struct{},
) (bool, string) {
	form := strings.ToUpper(strings.TrimSpace(event.FormType))
	if ownership.SupportsForm(form) {
		return true, fmt.Sprintf(
			"form type %q is handled by the ownership pipeline", form)
	}

	if !filingforms.SupportsFormType(form) {
		return false, fmt.Sprintf(
			"form type %q is not supported by the financial filing parser",
			form,
		)
	}

	if _, enabled := forms[form]; !enabled {
		return false, fmt.Sprintf(
			"form type %q is not enabled by CHOP_EDGAR_FORM_TYPES", form)
	}

	if strings.TrimSpace(setName) == "" {
		return false, "CHOP_EDGAR_SET is not configured"
	}

	cik, err := constituents.NormalizeCIK(event.CIK)
	if err != nil {
		return false, "filing has an invalid CIK"
	}

	if _, included := ciks[cik]; !included {
		return false, "company is outside CHOP_EDGAR_SET=" + setName
	}

	return true, "supported form and member of CHOP_EDGAR_SET=" + setName
}
