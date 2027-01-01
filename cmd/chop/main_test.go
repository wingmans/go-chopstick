package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/operator"
)

func testDefaults() commandDefaults {
	return commandDefaults{
		FromYear: "2020", Set: "test-set", NATSURL: "nats://test:4222",
		UserAgent: "test-agent", CommandAddress: "127.0.0.1:8084",
		HTTPAddress: "127.0.0.1:8083",
	}
}

func TestCommandDefaultsAliasesAndRepeatedFlags(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"index", "-y", "2021", "-r"}, "index refresh"},
		{[]string{"ownership", "--cik=1536411", "-f", "4", "--noop"}, "ownership backfill"},
		{[]string{"doctor", "--verbose", "--upstream=https://www.sec.gov/"}, "doctor check"},
		{[]string{"failures", "--limit=12"}, "failures list"},
		{[]string{"coverage", "-s", "golden", "-c", "1", "-f", "10-K", "-m", "master.tsv", "-d", "parsed", "-o", "report.json"}, "coverage"},
		{[]string{"filings", "-f", "10-K", "-f", "10-Q", "-r"}, "filings"},
		{[]string{"parse", "--file=one.txt", "--file=two.txt", "-n"}, "parse"},
		{[]string{"artifacts", "extract", "--cik=1", "--accession=a", "--type=instance", "--type=schema",
			"--document=one.xml", "--document=two.xsd"}, "artifacts extract"},
	} {
		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		parsed, err := parser.Parse(test.args)
		if err != nil {
			t.Fatalf("%v: %v", test.args, err)
		}

		if parsed.Command() != test.want {
			t.Fatalf("%v selected %q, want %q", test.args, parsed.Command(), test.want)
		}

		switch test.want {
		case "filings":
			if !slices.Equal(model.Filings.FormTypes, []string{"10-K", "10-Q"}) || !model.Filings.Reprocess {
				t.Errorf("filings: %+v", model.Filings)
			}
		case "parse":
			if !slices.Equal(model.Parse.Files, []string{"one.txt", "two.txt"}) || !model.Parse.Noop {
				t.Errorf("parse: %+v", model.Parse)
			}
		case "artifacts extract":
			extract := model.Artifacts.Extract
			if !slices.Equal(extract.Types, []string{"instance", "schema"}) || !slices.Equal(extract.Documents, []string{"one.xml", "two.xsd"}) {
				t.Errorf("extract: %+v", extract)
			}
		}
	}
}

func TestArtifactsCleanRequiresConfirmationAndMatchingManifest(t *testing.T) {
	t.Parallel()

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
		{"true", []string{"--confirm=true"}, target, "", true},
		{"mismatched manifest", []string{"--confirm"}, sibling, "manifest does not match", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			bundles := map[string]string{
				target:  fmt.Sprintf(manifest, test.accession),
				sibling: fmt.Sprintf(manifest, sibling),
			}

			for accession, data := range bundles {
				writeIngestFixture(t, filepath.Join(root, cik, accession, "manifest.json"), data)
			}

			var model cli

			parser, err := newParser(&model, testDefaults())
			if err != nil {
				t.Fatal(err)
			}

			args := []string{
				"artifacts", "clean", "--artifacts-dir", root,
				"--cik", cik, "--accession", target,
			}

			parsed, err := parser.Parse(append(args, test.flags...))
			if err != nil {
				t.Fatal(err)
			}

			err = runCommand(parsed, t.Context(), &commandRuntime{})
			if test.wantErr == "" {
				if err != nil {
					t.Error(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("clean error = %v, want %q", err, test.wantErr)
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

func TestIngestSetManifest(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CHOP_DATA_DIR", root)
	manifest := filepath.Join(root, "sets", "sp500.json")

	if err := os.Mkdir(filepath.Dir(manifest), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(manifest, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		flags []string
		want  string
	}{
		{nil, "golden/us-gaap.json"},
		{[]string{"--manifest", "custom.json"}, "custom.json"},
		{[]string{"--set", "sp500"}, manifest},
		{[]string{"--set", "sp500", "--manifest", "custom.json"}, ""},
		{[]string{"--set", "../sp500"}, ""},
		{[]string{"--set", "missing"}, ""},
	} {
		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		var got string
		if _, err = parser.Parse(append([]string{"ingest", "status"}, test.flags...)); err == nil {
			got, err = model.Ingest.Status.manifestPath(environmentDefaults().DataDir)
		}

		if got != test.want || (err != nil) != (test.want == "") {
			t.Errorf("flags %v resolved to %q with error %v, want %q", test.flags, got, err, test.want)
		}
	}
}

func TestCancellationWithCleanupFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	interrupted := fmt.Errorf("resume history: %w", ctx.Err())
	if !startup.CancellationOnly(operator.ClassifyError(ctx, errors.Join(interrupted, nil))) {
		t.Fatal("ordinary cancellation should exit successfully")
	}

	closeErr := errors.New("close ownership database")
	classified := operator.ClassifyError(ctx, errors.Join(errors.Join(interrupted, closeErr), nil))

	if startup.CancellationOnly(classified) || !errors.Is(classified, closeErr) || !errors.Is(classified, context.Canceled) {
		t.Fatalf("cleanup failure lost during cancellation: %v", classified)
	}

	if startup.CancellationOnly(operator.ClassifyError(ctx, closeErr)) {
		t.Fatal("cancelling the context hid a close failure")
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
