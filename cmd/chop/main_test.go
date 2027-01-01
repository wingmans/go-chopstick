package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
)

func TestArtifactsCleanRequiresConfirmationAndMatchingManifest(t *testing.T) {
	const (
		cik      = "0000000123"
		target   = "0000000123-24-000001"
		sibling  = "0000000123-24-000002"
		manifest = `{"generated_by":"chopstick-edgar-artifacts","cik":"0000000123","accession":"%s"}`
	)

	for _, test := range []struct {
		name      string
		flags     []string
		accession string
		wantErr   string
		removed   bool
	}{
		{"omitted", nil, target, "--confirm is required", false},
		{"false", []string{"--confirm=false"}, target, "--confirm is required", false},
		{"preview despite confirmation", []string{"--confirm", "--noop"}, target, "", false},
		{"confirmed", []string{"--confirm"}, target, "", true},
		{"mismatched manifest", []string{"--confirm"}, sibling, "manifest does not match", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv(appdata.EnvName, root)

			bundles := map[string]string{
				target:  fmt.Sprintf(manifest, test.accession),
				sibling: fmt.Sprintf(manifest, sibling),
			}

			for accession, data := range bundles {
				writeIngestFixture(t, filepath.Join(root, cik, accession, "manifest.json"), data)
			}

			args := append([]string{
				"artifacts", "clean", "--artifacts-dir", root,
				"--cik", cik, "--accession", target,
			}, test.flags...)

			if test.wantErr == "" {
				if code, _, diag := captureCommand(t, args...); code != 0 {
					t.Fatalf("clean exit %d: %s", code, diag)
				}
			} else if diag := failedCommand(t, args...); !strings.Contains(diag, test.wantErr) {
				t.Errorf("clean error = %q, want %q", diag, test.wantErr)
			}

			for accession, data := range bundles {
				dir := filepath.Join(root, cik, accession)
				if accession == target && test.removed {
					if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
						t.Errorf("expected removal of %s, stat error = %v", dir, err)
					}

					continue
				}

				got, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
				if err != nil || string(got) != data {
					t.Errorf("expected unchanged bundle %s, got manifest %q, error = %v", dir, got, err)
				}
			}
		})
	}
}

func TestOperatorErrorSurvivesLogFiltering(t *testing.T) {
	for _, level := range []string{"off", "critical", "info"} {
		diagnostic := failedCommand(t, "--log="+level, "parse", "--file=x.sql")
		if diagnostic != "--file must name a .txt submission\n" {
			t.Errorf("log %s: stderr = %q", level, diagnostic)
		}
	}
}
