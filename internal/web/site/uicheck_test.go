package site

import (
	"os"
	"strconv"
	"testing"

	uitest "github.com/wingmans/htmx-linter"
)

func TestUISources(t *testing.T) {
	const envVar = "CHOPSTICK_UI_WARNINGS_AS_ERRORS"

	value := os.Getenv(envVar)
	if value == "" {
		value = "false"
	}

	strict, err := strconv.ParseBool(value)
	if err != nil {
		t.Fatalf("invalid %s: %v", envVar, err)
	}

	uitest.ReportSourceRules(t, ".", uitest.DefaultLintConfig(), strict)
	uitest.ReportSourceRules(t, "../templates", uitest.DefaultLintConfig(), strict)
}
