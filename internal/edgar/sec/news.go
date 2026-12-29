package sec

import (
	"slices"
	"strings"
)

const (
	IPOCandidates     = "ipo"
	SpinoffCandidates = "spinoff"
)

// NewsCandidateForms returns the filing forms for a candidate topic.
func NewsCandidateForms(topic string) []string {
	switch topic {
	case IPOCandidates:
		return []string{"S-1", "S-1/A", "F-1", "F-1/A"}
	case SpinoffCandidates:
		return []string{"10-12B", "10-12B/A"}
	default:
		return nil
	}
}

// NewsCandidateTopic classifies public filings by form, before document review.
func NewsCandidateTopic(form string) string {
	form = strings.ToUpper(strings.TrimSpace(form))

	switch {
	case slices.Contains(NewsCandidateForms(IPOCandidates), form):
		return IPOCandidates
	case slices.Contains(NewsCandidateForms(SpinoffCandidates), form):
		return SpinoffCandidates
	default:
		return ""
	}
}
