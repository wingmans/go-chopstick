package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadPreservesExistingEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("EXISTING=file\nNEW_VALUE='from file'\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("EXISTING", "shell")

	if err := os.Unsetenv("NEW_VALUE"); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.Unsetenv("NEW_VALUE") })

	values, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}

	if value := os.Getenv("EXISTING"); value != "shell" {
		t.Fatalf("EXISTING = %q", value)
	}

	if value := values["NEW_VALUE"]; value != "from file" || values["EXISTING"] != "file" || os.Getenv("NEW_VALUE") != "" {
		t.Fatalf("NEW_VALUE = %q", value)
	}
}

func TestReadAllowsMissingFile(t *testing.T) {
	if _, err := Read(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Fatal(err)
	}
}
