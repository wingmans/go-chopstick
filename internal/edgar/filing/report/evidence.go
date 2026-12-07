package report

import (
	"sort"
	"strings"

	filingview "wingman.com/chopstick/internal/edgar/filing"
	"wingman.com/chopstick/internal/edgar/parser"
)

// metricPresence checks which metrics are present in the filing view and which are missing according to the taxonomy.
func metricPresence(view filingview.View, taxonomy filingview.Taxonomy) (map[string]string, []string, map[string][]string, map[string][]string) {
	present := make(map[string]string)

	for _, group := range view.Summary {
		for _, row := range group.Rows {
			if row.Key != "" {
				present[row.Key] = "present"
			}
		}
	}

	for _, statement := range []filingview.StatementView{
		view.Statements.Income, view.Statements.Balance, view.Statements.CashFlow,
	} {
		for _, group := range statement.Groups {
			for _, row := range group.Rows {
				if row.Key != "" {
					present[row.Key] = "present"
				}
			}
		}
	}

	metrics := make(map[string]string, len(taxonomy.Metrics))
	missing := make([]string, 0)
	missingByTier := make(map[string][]string)
	relatedEvidence := make(map[string][]string)

	for _, metric := range taxonomy.Metrics {
		if _, ok := present[metric.Key]; ok {
			metrics[metric.Key] = "present"

			continue
		}

		tier := metricCoverageTier(metric)
		if tier == "supplemental" {
			metrics[metric.Key] = "supplemental_missing"

			continue
		}

		metrics[metric.Key] = "missing"
		missing = append(missing, metric.Key)
		missingByTier[tier] = append(missingByTier[tier], metric.Key)

		if related := presentRelatedMetrics(metric.Key, present); len(related) > 0 {
			relatedEvidence[metric.Key] = related
		}
	}

	sort.Strings(missing)

	for tier := range missingByTier {
		sort.Strings(missingByTier[tier])
	}

	if len(missingByTier) == 0 {
		missingByTier = nil
	}

	if len(relatedEvidence) == 0 {
		relatedEvidence = nil
	}

	return metrics, missing, missingByTier, relatedEvidence
}

// metricCoverageTier determines the coverage tier of a given metric. If the tier is not specified, it defaults to "core".
func metricCoverageTier(metric filingview.MetricDefinition) string {
	tier := strings.TrimSpace(metric.CoverageTier)
	if tier == "" {
		return "core"
	}

	return tier
}

// presentRelatedMetrics returns a list of related metrics that are present for a given metric.
func presentRelatedMetrics(metric string, present map[string]string) []string {
	candidates := relatedCoverageMetrics(metric)

	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if _, ok := present[candidate]; ok {
			result = append(result, candidate)
		}
	}

	return result
}

// relatedCoverageMetrics returns a list of metrics that are related to the given metric for coverage purposes.
func relatedCoverageMetrics(metric string) []string {
	switch metric {
	case "eps_diluted":
		return []string{"eps_basic"}
	case "liabilities":
		return []string{"liabilities_and_equity", "current_liabilities"}
	case "equity":
		return []string{"equity_including_noncontrolling_interest", "liabilities_and_equity"}
	default:
		return nil
	}
}

func metricDimensionalEvidence(path string, missing []string) map[string][]string {
	if len(missing) == 0 {
		return nil
	}

	source, err := parser.LoadParsedFiling(path)
	if err != nil {
		// Dimensional evidence is advisory. Coverage should still report the
		// compact view when the source parse is unavailable or incompatible.
		return nil
	}

	return sourceDimensionalEvidence(source, missing)
}

func sourceDimensionalEvidence(filing *parser.ParsedFiling, missing []string) map[string][]string {
	if filing == nil {
		return nil
	}

	missingSet := make(map[string]struct{}, len(missing))
	for _, metric := range missing {
		missingSet[metric] = struct{}{}
	}

	evidence := make(map[string][]string)

	// Compact filing views intentionally ignore dimensional contexts. This
	// source-level check preserves a review hint without promoting dimensional
	// facts into canonical metric presence.
	if _, ok := missingSet["eps_diluted"]; ok && hasDimensionalUSGAAPFact(filing, "EarningsPerShareBasic") {
		evidence["eps_diluted"] = append(evidence["eps_diluted"], "eps_basic")
	}

	if len(evidence) == 0 {
		return nil
	}

	for metric := range evidence {
		sort.Strings(evidence[metric])
	}

	return evidence
}

func hasDimensionalUSGAAPFact(filing *parser.ParsedFiling, concept string) bool {
	for _, instance := range filing.Instances {
		dimensionalContexts := make(map[string]struct{}, len(instance.Contexts))
		for _, context := range instance.Contexts {
			if len(context.Dimensions) > 0 {
				dimensionalContexts[context.ID] = struct{}{}
			}
		}

		for _, fact := range instance.Facts {
			if fact.Nil || strings.TrimSpace(fact.Value) == "" {
				continue
			}

			if fact.Concept.Local != concept || !usGAAPNamespace(fact.Concept.Namespace) {
				continue
			}

			if _, ok := dimensionalContexts[fact.ContextRef]; ok {
				return true
			}
		}
	}

	return false
}

func usGAAPNamespace(namespace string) bool {
	return strings.Contains(namespace, "/us-gaap/") ||
		strings.Contains(namespace, "/us-gaap:")
}
