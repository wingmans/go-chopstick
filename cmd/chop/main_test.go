package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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

func TestKongParsesCommandHierarchy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		command string
		check   func(*testing.T, cli)
	}{
		{
			name:    "backfill",
			args:    []string{"backfill"},
			command: "backfill",
		},
		{
			name:    "repeated filing forms",
			args:    []string{"filings", "-f", "10-K", "-f", "10-Q", "-r"},
			command: "filings",
			check: func(t *testing.T, model cli) {
				t.Helper()

				if len(model.Filings.FormTypes) != 2 ||
					!model.Filings.Reprocess {
					t.Fatalf("unexpected filings: %+v", model.Filings)
				}
			},
		},
		{
			name: "repeated parse files",
			args: []string{
				"parse", "--file", "one.txt", "--file",
				"two.txt", "-n",
			},
			command: "parse",
			check: func(t *testing.T, model cli) {
				t.Helper()

				if len(model.Parse.Files) != 2 || !model.Parse.Noop {
					t.Fatalf("unexpected parse: %+v", model.Parse)
				}
			},
		},
		{
			name:    "coverage aliases",
			args:    []string{"coverage", "-s", "golden", "-c", "1", "-f", "10-K", "-m", "master.tsv", "-d", "parsed", "-o", "report.json"},
			command: "coverage",
		},
		{
			name:    "default index refresh",
			args:    []string{"index", "-y", "2021", "-r"},
			command: "index refresh",
			check: func(t *testing.T, model cli) {
				t.Helper()

				if model.Index.Refresh.FromYear != "2021" ||
					!model.Index.Refresh.Latest {
					t.Fatalf("unexpected index: %+v", model.Index.Refresh)
				}
			},
		},
		{
			name:    "explicit index refresh",
			args:    []string{"index", "refresh"},
			command: "index refresh",
		},
		{
			name:    "index import",
			args:    []string{"index", "import", "--latest"},
			command: "index import",
		},
		{
			name:    "index status",
			args:    []string{"index", "status"},
			command: "index status",
		},
		{
			name:    "ingest status",
			args:    []string{"ingest", "status"},
			command: "ingest status",
		},
		{
			name:    "forex status",
			args:    []string{"forex", "status", "--currency-denom", "EUR", "--verbose"},
			command: "forex status",
		},
		{
			name:    "forex sync",
			args:    []string{"forex", "sync", "--currency", "GBP", "--from", "2026-11-20", "--to", "2026-11-24"},
			command: "forex sync",
		},
		{
			name:    "default ownership backfill",
			args:    []string{"ownership", "--cik", "1536411", "-f", "4", "--noop"},
			command: "ownership backfill",
			check: func(t *testing.T, model cli) {
				t.Helper()

				if valueOrEmpty(model.Ownership.Backfill.CIK) != "1536411" ||
					len(model.Ownership.Backfill.FormTypes) != 1 ||
					!model.Ownership.Backfill.Noop {
					t.Fatalf("unexpected ownership: %+v",
						model.Ownership.Backfill)
				}
			},
		},
		{
			name:    "ownership status",
			args:    []string{"ownership", "status"},
			command: "ownership status",
		},
		{
			name:    "artifacts list",
			args:    []string{"artifacts", "list", "--cik", "1", "--accession", "a"},
			command: "artifacts list",
		},
		{
			name: "artifacts extract repeated options",
			args: []string{
				"artifacts", "extract", "--cik", "1", "--accession", "a",
				"--type", "instance", "--type", "schema",
				"--document", "one.xml", "--document", "two.xsd",
			},
			command: "artifacts extract",
			check: func(t *testing.T, model cli) {
				t.Helper()

				if len(model.Artifacts.Extract.Types) != 2 ||
					len(model.Artifacts.Extract.Documents) != 2 {
					t.Fatalf("unexpected extract: %+v", model.Artifacts.Extract)
				}
			},
		},
		{
			name:    "artifacts serve",
			args:    []string{"artifacts", "serve", "--cik", "1", "--accession", "a"},
			command: "artifacts serve",
		},
		{
			name:    "artifacts clean",
			args:    []string{"artifacts", "clean", "--cik", "1", "--accession", "a"},
			command: "artifacts clean",
		},
		{
			name:    "taxonomy lint",
			args:    []string{"taxonomy", "lint"},
			command: "taxonomy lint",
		},
		{
			name:    "taxonomy coverage",
			args:    []string{"taxonomy", "coverage", "--format", "json"},
			command: "taxonomy coverage",
		},
		{
			name:    "doctor",
			args:    []string{"doctor"},
			command: "doctor check",
		},
		{
			name:    "doctor with existing flags",
			args:    []string{"doctor", "--verbose", "--upstream", "https://www.sec.gov/"},
			command: "doctor check",
		},
		{
			name:    "doctor repair dry run",
			args:    []string{"doctor", "repair", "--dry-run", "--set", "sp500"},
			command: "doctor repair",
		},
		{
			name:    "status",
			args:    []string{"status"},
			command: "status",
		},
		{
			name:    "rebuild edgar",
			args:    []string{"rebuild", "edgar", "--confirm"},
			command: "rebuild edgar",
		},
		{
			name:    "default failures list",
			args:    []string{"failures", "--limit", "12"},
			command: "failures list",
			check: func(t *testing.T, model cli) {
				t.Helper()

				if model.Failures.List.Limit != 12 {
					t.Fatalf("unexpected failures: %+v", model.Failures.List)
				}
			},
		},
		{
			name:    "explicit failures list",
			args:    []string{"failures", "list"},
			command: "failures list",
		},
		{
			name:    "failures retry",
			args:    []string{"failures", "retry", "--stage", "download"},
			command: "failures retry",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var model cli

			parser, err := newParser(&model, testDefaults())
			if err != nil {
				t.Fatal(err)
			}

			parsed, err := parser.Parse(test.args)
			if err != nil {
				t.Fatal(err)
			}

			if parsed.Command() != test.command {
				t.Fatalf("command = %q, want %q", parsed.Command(),
					test.command)
			}

			if test.check != nil {
				test.check(t, model)
			}
		})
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

func TestKongParsesPriceCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		command string
	}{
		{
			name: "fetch", command: "prices fetch",
			args: []string{
				"prices", "fetch", "--set", "sp500", "--ticker", "msft", "--ticker", "aapl",
				"--max-symbols", "2", "--max-duration", "30s",
			},
		},
		{
			name: "sync", command: "prices sync",
			args: []string{"prices", "sync", "--set", "sp500", "--sync-timeout", "4h"},
		},
		{
			name: "status", command: "prices status",
			args: []string{"prices", "status", "--set", "sp500", "--to", "2026-11-03"},
		},
		{
			name: "repair", command: "prices repair",
			args: []string{
				"prices", "repair", "--set", "sp500", "--ticker", "MSFT",
				"--from", "2026-10-01", "--to", "2026-10-31",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var model cli

			parser, err := newParser(&model, testDefaults())
			if err != nil {
				t.Fatal(err)
			}

			parsed, err := parser.Parse(test.args)
			if err != nil {
				t.Fatal(err)
			}

			if parsed.Command() != test.command {
				t.Fatalf("command = %q, want %q", parsed.Command(), test.command)
			}

			if test.name == "fetch" &&
				(len(model.Prices.Fetch.Tickers) != 2 ||
					model.Prices.Fetch.MaxSymbols != 2 ||
					model.Prices.Fetch.MaxDuration.String() != "30s") {
				t.Fatalf("unexpected price fetch: %+v", model.Prices.Fetch)
			}
		})
	}
}

func TestPriceSetSelection(t *testing.T) {
	t.Parallel()

	for _, command := range []string{"fetch", "sync", "status", "repair", "reprocess"} {
		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		args := []string{
			"prices", command, "--set", "russell1000", "--set", "russell2500", "-t", "iwb",
			"--from", "2026-12-01", "--to", "2026-12-16",
		}
		if _, err := parser.Parse(args); err != nil {
			t.Fatal(err)
		}

		sets := map[string][]string{
			"fetch": model.Prices.Fetch.Sets, "sync": model.Prices.Sync.Sets,
			"status": model.Prices.Status.Sets, "repair": model.Prices.Repair.Sets,
			"reprocess": model.Prices.Reprocess.Sets,
		}
		if !slices.Equal(sets[command], []string{"russell1000", "russell2500"}) {
			t.Fatalf("prices %s sets = %v", command, sets[command])
		}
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

func TestKongRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"unknown"},
		{"artifacts", "extract", "--cik", "1"},
		{"failures", "retry", "--stage", "unknown"},
		{"taxonomy", "lint", "--format", "yaml"},
		{"prices", "repair", "--ticker", "MSFT"},
		{"prices", "sync", "--set", "sp500", "--set", "russell1000", "--manifest", "custom.json"},
		{"setup", "--polling", "--analysis"},
		{"setup", "--ownership", "--market"},
	} {
		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		if _, err := parser.Parse(args); err == nil {
			t.Fatalf("Parse(%v) succeeded", args)
		}
	}
}

func TestReadAccessions(t *testing.T) {
	const number = "0000000123-26-000001"

	path := filepath.Join(t.TempDir(), "accessions.txt")
	if _, err := readAccessions(path); err == nil {
		t.Fatal("accepted missing file")
	}

	for _, invalid := range []string{"", " \r\n", number + "\nbad", number + ".txt", "dir/" + number, "0000000123-26-00000x"} {
		if err := os.WriteFile(path, []byte(invalid), 0o600); err != nil {
			t.Fatal(err)
		}

		if _, err := readAccessions(path); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}

	if err := os.WriteFile(path, []byte(" "+number+"\r\n\n"+number), 0o600); err != nil {
		t.Fatal(err)
	}

	var model cli

	parser, err := newParser(&model, testDefaults())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.Parse([]string{"filings", "--accessions-file", path}); err != nil {
		t.Fatal(err)
	}

	if model.Filings.AccessionsFile == nil {
		t.Fatal("missing --accessions-file")
	}

	got, err := readAccessions(*model.Filings.AccessionsFile)
	if _, ok := got[number]; err != nil || len(got) != 1 || !ok {
		t.Fatalf("accessions = %v, err = %v", got, err)
	}
}

func TestTypedCommandsRejectInvalidCombinations(t *testing.T) {
	t.Parallel()

	tests := [][]string{
		{"parse", "--file", "one.txt", "--cik", "123"},
		{"parse", "--file", "one.xml"},
		{"rebuild", "edgar", "--set", "golden"},
		{"ownership", "--form-type", "10-K", "--noop"},
		{"failures", "--limit", "0"},
	}

	for _, args := range tests {
		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		parsed, err := parser.Parse(args)
		if err != nil {
			continue
		}

		runtime := &commandRuntime{
			Logger: slog.New(slog.DiscardHandler),
		}

		err = runCommand(parsed, context.Background(), runtime)
		if err == nil {
			t.Errorf("Run(%v) succeeded", args)
		} else if strings.Contains(err.Error(), "binding") {
			t.Errorf("Run(%v) failed to bind context: %v", args, err)
		}
	}
}

func TestNoArgumentsSelectHelp(t *testing.T) {
	t.Parallel()

	args := argsWithDefaultHelp(nil)
	if len(args) != 1 || args[0] != "--help" {
		t.Fatalf("argsWithDefaultHelp(nil) = %v", args)
	}
}

func TestForexSelectsHelpWithoutSubcommand(t *testing.T) {
	t.Parallel()

	for _, input := range [][]string{{"forex"}, {"forex", "-?"}} {
		args := argsWithDefaultHelp(input)
		if len(args) != 2 || args[0] != "forex" || args[1] != "--help" {
			t.Errorf("argsWithDefaultHelp(%v) = %v", input, args)
		}
	}
}

func TestEnvironmentDefaultsReachKong(t *testing.T) {
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "2024")
	t.Setenv("CHOP_EDGAR_SET", "golden")
	t.Setenv("CHOP_NATS_URL", "nats://example.test:4222")

	defaults := environmentDefaults()

	var model cli

	parser, err := newParser(&model, defaults)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.Parse([]string{"backfill"}); err != nil {
		t.Fatal(err)
	}

	if model.Backfill.FromYear != "2024" || model.Backfill.Set != "golden" ||
		model.Backfill.NATSURL != "nats://example.test:4222" {
		t.Fatalf("environment defaults not applied: %+v", model.Backfill)
	}
}

func TestOwnershipQualityCLI(t *testing.T) {
	t.Parallel()

	var model cli

	parser, err := newParser(&model, testDefaults())
	if err != nil {
		t.Fatal(err)
	}

	args := []string{"ownership", "quality", "--quarter", "2026-06-30", "--issue", "scale", "--cik", "1536411", "--csv", "--verbose"}

	parsed, err := parser.Parse(args)
	if err != nil {
		t.Fatal(err)
	}

	options := model.Ownership.Quality
	if parsed.Command() != "ownership quality" || options.CIK != "1536411" || !options.CSV ||
		options.Quarter != "2026-06-30" || options.Issue != "scale" {
		t.Fatalf("quality flags: %+v", options)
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

func failedCommand(t *testing.T, args ...string) string {
	t.Helper()

	code, out, diag := captureCommand(t, args...)
	if code != 1 || out != "" {
		t.Fatalf("%v: exit %d stdout %q", args, code, out)
	}

	return diag
}

func captureCommand(t *testing.T, args ...string) (int, string, string) {
	t.Helper()

	capture := func() *os.File {
		t.Helper()

		file, err := os.CreateTemp(t.TempDir(), "output")
		if err != nil {
			t.Fatal(err)
		}

		t.Cleanup(func() { _ = file.Close() })

		return file
	}

	stdout, stderr := os.Stdout, os.Stderr
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()

	out, diag := capture(), capture()
	os.Stdout, os.Stderr = out, diag

	code := Run(args)

	output, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatalf("%v: exit %d stdout %q read error %v", args, code, output, err)
	}

	message, err := os.ReadFile(diag.Name())
	if err != nil {
		t.Fatal(err)
	}

	return code, string(output), string(message)
}

func TestResumeValidatesAttemptsBeforeGateway(t *testing.T) {
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid")

	for _, attempts := range []string{"0", "-1"} {
		got := failedCommand(t, "ownership", "resume", "--max-attempts="+attempts)
		if !strings.Contains(got, "attempts must be positive") {
			t.Errorf("attempts %s: %s", attempts, got)
		}
	}

	var model cli

	parser, err := newParser(&model, testDefaults())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.Parse([]string{"ownership", "resume"}); err != nil || model.Ownership.Resume.MaxAttempts != 5 {
		t.Fatalf("default attempts %d: %v", model.Ownership.Resume.MaxAttempts, err)
	}
}
