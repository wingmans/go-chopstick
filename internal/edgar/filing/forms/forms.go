package forms

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// SupportedFormTypes returns the forms deliberately supported by the parser
// pipeline. Callers receive a copy so this remains the single capability list.
func SupportedFormTypes() []string {
	return []string{"10-K", "10-K/A", "10-Q", "10-Q/A", "8-K", "8-K/A"}
}

// SupportsFormType reports whether a form is an intentional parser input.
func SupportsFormType(form string) bool {
	return slices.Contains(SupportedFormTypes(), strings.ToUpper(strings.TrimSpace(form)))
}

// ValidateSupportedFormTypes normalizes and validates an explicit form list.
func ValidateSupportedFormTypes(forms []string) ([]string, error) {
	seen := make(map[string]struct{}, len(forms))
	result := make([]string, 0, len(forms))

	for _, form := range forms {
		form = strings.ToUpper(strings.TrimSpace(form))
		if form == "" {
			continue
		}

		if !SupportsFormType(form) {
			return nil, fmt.Errorf("unsupported form type %q; supported: %s",
				form, strings.Join(SupportedFormTypes(), ","))
		}

		if _, exists := seen[form]; exists {
			continue
		}

		seen[form] = struct{}{}
		result = append(result, form)
	}

	sort.Strings(result)

	return result, nil
}
