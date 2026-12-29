package main

import (
	"encoding/json"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/ingest/daemon"
)

func TestSubmitIndexImportSendsTypedRequest(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(t.Context(),
		"tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	received := make(chan daemon.Request, 1)
	serverErr := make(chan error, 1)

	go func() {
		connection, acceptErr := listener.Accept()
		if acceptErr != nil {
			serverErr <- acceptErr

			return
		}
		defer func() { _ = connection.Close() }()

		payload, readErr := io.ReadAll(connection)
		if readErr != nil {
			serverErr <- readErr

			return
		}

		var request daemon.Request
		if decodeErr := json.Unmarshal(payload, &request); decodeErr != nil {
			serverErr <- decodeErr

			return
		}

		received <- request

		_, serverErrValue := connection.Write(
			[]byte(`{"index_import":{"accepted":true}}`))
		serverErr <- serverErrValue
	}()

	file := filepath.Join(t.TempDir(), "2025-QTR1.tsv")

	command := indexImportCLI{
		CommandAddress: listener.Addr().String(), File: file, Year: 2025, DryRun: true,
	}
	if err := command.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	request := <-received
	if request.Command != daemon.CommandImportIndex ||
		request.IndexImport == nil || request.IndexImport.File != file || request.IndexImport.Year != 2025 ||
		!request.IndexImport.DryRun {
		t.Fatalf("request = %+v", request)
	}

	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

func TestFailureLimitBeforeDial(t *testing.T) {
	for _, limit := range []string{"", "0", "1", "500", "501"} {
		args := []string{"failures", "list", "--command-address=invalid"}
		if limit != "" {
			args = append(args, "--limit="+limit)
		}

		want := "connect to invalid"
		if limit == "0" || limit == "501" {
			want = "--limit must be between 1 and 500"
		}

		if got := failedCommand(t, args...); !strings.Contains(got, want) {
			t.Errorf("limit %q: %s", limit, got)
		}
	}
}
