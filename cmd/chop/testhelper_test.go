package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func startTestJetStream(t *testing.T) string {
	t.Helper()

	const binary = "../../.tools/bin/nats-server"

	if _, err := os.Stat(binary); errors.Is(err, os.ErrNotExist) {
		t.Skip("local nats-server is unavailable; install it with make deps")
	} else if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()

	path, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	server := exec.CommandContext(ctx, binary, "-js", "-a", "127.0.0.1", "-p", "-1",
		"-sd", "stream", "--ports_file_dir", ".")
	server.Path = path

	server.Dir = dir
	if err := server.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cancel()

		_ = server.Wait()
	})

	portFile := filepath.Join(dir, "nats-server_"+strconv.Itoa(server.Process.Pid)+".ports")

	ready, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	for {
		var ports struct {
			NATS []string `json:"nats"`
		}

		contents, err := os.ReadFile(portFile)
		if err == nil && json.Unmarshal(contents, &ports) == nil && len(ports.NATS) > 0 {
			return ports.NATS[0]
		}

		select {
		case <-ready.Done():
			t.Fatalf("read NATS ports file %s: %v", portFile, err)
		case <-ticker.C:
		}
	}
}

func writeIngestFixture(t *testing.T, path, data string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}
