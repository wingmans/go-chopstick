package cli

import (
	"context"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/platform/appdata"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

func TestSetupInitializesOnlyTheSelectedEDGARDatabase(t *testing.T) {
	for _, target := range []struct {
		name    string
		inspect func(context.Context, string) error
	}{
		{"polling", ingest.InspectPolling},
		{"analysis", filingstore.InspectSchema},
		{"ownership", ownershipstore.InspectSchema},
	} {
		t.Run(target.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv(appdata.EnvName, root)

			var model cli

			parser, err := newParser(&model, testDefaults())
			if err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(root, "custom "+target.name+".db")

			parsed, err := parser.Parse([]string{
				"setup", "--" + target.name, "--" + target.name + "-db", path,
				"--nats-url", "nats://127.0.0.1:0",
			})
			if err != nil {
				t.Fatal(err)
			}

			if err := runCommand(parsed, t.Context(), &commandRuntime{}); err != nil {
				t.Fatal(err)
			}

			if err := target.inspect(t.Context(), path); err != nil {
				t.Fatal(err)
			}

			databases, err := filepath.Glob(filepath.Join(root, "*.db"))
			if err != nil || len(databases) != 1 {
				t.Fatalf("created databases = %v, error = %v", databases, err)
			}
		})
	}
}
