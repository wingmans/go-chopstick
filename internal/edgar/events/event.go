package events

import "time"

// Event represents the unified schema for both master.zip and RSS feeds.
type Event struct {
	SchemaVersion    int       `json:"schema_version"`
	EventID          string    `json:"event_id"`
	AccessionNumber  string    `json:"accession_number"`
	CIK              string    `json:"cik"`
	CompanyName      string    `json:"company_name"`
	FormType         string    `json:"form_type"`
	FilingDate       string    `json:"filing_date"`
	FilingPath       string    `json:"filing_path"`
	IndexPath        string    `json:"index_path"`
	FilingURL        string    `json:"filing_url"`
	SourceFeed       string    `json:"source_feed"` // "BATCH" or "ATOM"
	Timestamp        time.Time `json:"observed_at"`
	Selected         *bool     `json:"selected,omitempty"`
	SelectionReason  string    `json:"selection_reason,omitempty"`
	SelectionMode    string    `json:"selection_mode,omitempty"`
	AcquisitionError string    `json:"acquisition_error,omitempty"`
	SelectionSet     string    `json:"selection_set,omitempty"`
}

// EventSchemaVersion is the serialized filing-event contract version.
const EventSchemaVersion = 1
