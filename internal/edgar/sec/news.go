package sec

import (
	"slices"
	"strings"
)

const (
	IPOCandidates     = "ipo"
	SpinoffCandidates = "spinoff"
)

var (
	ipoForms     = []string{"S-1", "S-1/A", "F-1", "F-1/A"}
	spinoffForms = []string{"10-12B", "10-12B/A"}
)

// NewsCandidateForms returns the filing forms for a candidate topic.
func NewsCandidateForms(topic string) []string {
	switch topic {
	case IPOCandidates:
		return slices.Clone(ipoForms)
	case SpinoffCandidates:
		return slices.Clone(spinoffForms)
	default:
		return nil
	}
}

// NewsCandidateTopic classifies public filings by form, before document review.
func NewsCandidateTopic(form string) string {
	form = strings.ToUpper(strings.TrimSpace(form))

	switch {
	case slices.Contains(ipoForms, form):
		return IPOCandidates
	case slices.Contains(spinoffForms, form):
		return SpinoffCandidates
	default:
		return ""
	}
}
