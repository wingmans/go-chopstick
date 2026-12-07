// Package dividend builds a company-level dividend register from local
// parsed filings.
package dividend

import (
	"context"
	"errors"
	"sort"
	"strings"

	"wingman.com/chopstick/internal/edgar/parser"
)

const SchemaVersion = 1

type View struct {
	SchemaVersion int           `json:"schema_version"`
	CIK           string        `json:"cik"`
	Company       string        `json:"company"`
	Events        []Event       `json:"events"`
	Observations  []Observation `json:"observations"`
}

type Event struct {
	ID              string   `json:"id"`
	DeclarationDate string   `json:"declaration_date,omitempty"`
	ExDate          string   `json:"ex_dividend_date,omitempty"`
	RecordDate      string   `json:"record_date,omitempty"`
	PayableDate     string   `json:"payable_date,omitempty"`
	AmountPerShare  string   `json:"amount_per_share,omitempty"`
	Currency        string   `json:"currency,omitempty"`
	Type            string   `json:"type"`
	Status          string   `json:"status"`
	Confidence      string   `json:"confidence"`
	Sources         []Source `json:"sources"`
}

type Observation struct {
	Kind         string `json:"kind"`
	Period       string `json:"period,omitempty"`
	ContextID    string `json:"context_id,omitempty"`
	ContextStart string `json:"context_start,omitempty"`
	ContextEnd   string `json:"context_end,omitempty"`
	Value        string `json:"value"`
	Unit         string `json:"unit,omitempty"`
	Accession    string `json:"accession"`
	FormType     string `json:"form_type"`
	FilingDate   string `json:"filing_date"`
}

type Source struct {
	Accession  string `json:"accession"`
	FormType   string `json:"form_type"`
	FilingDate string `json:"filing_date"`
	Document   string `json:"document,omitempty"`
	Evidence   string `json:"evidence,omitempty"`
}

// ReplaceFilingContribution replaces the events and observations contributed
// by the filing's accession with freshly extracted data.
func ReplaceFilingContribution(ctx context.Context, current View, parsedDir, filingsDir string,
	filing *parser.ParsedFiling,
) (View, error) {
	if filing == nil {
		return View{}, errors.New("dividend view requires a filing")
	}

	events, observations, err := Extract(ctx, parsedDir, filingsDir, filing)
	if err != nil {
		return View{}, err
	}

	accession := filing.Metadata.Accession

	merged := View{
		SchemaVersion: SchemaVersion,
		CIK:           canonicalCIK(filing.Metadata.CIK),
		Company:       current.Company,
		Events:        make([]Event, 0, len(current.Events)+len(events)),
		Observations:  make([]Observation, 0, len(current.Observations)+len(observations)),
	}
	if merged.Company == "" && len(filing.Metadata.Filers) > 0 {
		merged.Company = filing.Metadata.Filers[0].Name
	}

	for _, event := range current.Events {
		sources := make([]Source, 0, len(event.Sources))
		for _, source := range event.Sources {
			if source.Accession != accession {
				sources = append(sources, source)
			}
		}

		if len(sources) > 0 {
			event.Sources = sources
			merged.Events = append(merged.Events, event)
		}
	}

	for _, observation := range current.Observations {
		if observation.Accession != accession {
			merged.Observations = append(merged.Observations, observation)
		}
	}

	merged.Events = append(merged.Events, events...)
	merged.Observations = append(merged.Observations, observations...)
	dedupeEvents(&merged)
	dedupeObservations(&merged)
	sort.Slice(merged.Observations, func(i, j int) bool {
		if merged.Observations[i].FilingDate != merged.Observations[j].FilingDate {
			return merged.Observations[i].FilingDate < merged.Observations[j].FilingDate
		}

		return merged.Observations[i].Accession < merged.Observations[j].Accession
	})

	return merged, nil
}

func dedupeEvents(view *View) {
	seen := make(map[string]int, len(view.Events))

	events := make([]Event, 0, len(view.Events))
	for _, event := range view.Events {
		if index, ok := seen[event.ID]; ok {
			events[index].Sources = append(events[index].Sources, event.Sources...)

			continue
		}

		seen[event.ID] = len(events)
		events = append(events, event)
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].DeclarationDate < events[j].DeclarationDate
	})
	view.Events = events
}

func dedupeObservations(view *View) {
	seen := make(map[string]struct{}, len(view.Observations))
	observations := make([]Observation, 0, len(view.Observations))

	for _, observation := range view.Observations {
		key := strings.Join([]string{
			observation.Kind, observation.Period, observation.ContextID,
			observation.ContextStart, observation.ContextEnd, observation.Value,
			observation.Unit, observation.Accession,
		}, "|")
		if _, ok := seen[key]; ok {
			continue
		}

		seen[key] = struct{}{}

		observations = append(observations, observation)
	}

	view.Observations = observations
}

func canonicalCIK(value string) string {
	value = strings.TrimSpace(value)

	value = strings.TrimLeft(value, "0")
	if value == "" {
		value = "0"
	}

	if len(value) > 10 {
		return ""
	}

	return strings.Repeat("0", 10-len(value)) + value
}
