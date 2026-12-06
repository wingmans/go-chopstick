package filings

import "wingman.com/chopstick/internal/constituents"

// canonicalCIK preserves significant digits while normalizing leading padding.
func canonicalCIK(value string) string {
	cik, _ := constituents.NormalizeCIK(value)

	return cik
}
