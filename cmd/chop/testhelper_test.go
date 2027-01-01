package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeIngestFixture(t *testing.T, path, data string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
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

	stdout, stderr := os.Stdout, os.Stderr
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()

	out, diag := captureFile(t), captureFile(t)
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

func captureFile(t *testing.T) *os.File {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = file.Close() })

	return file
}
