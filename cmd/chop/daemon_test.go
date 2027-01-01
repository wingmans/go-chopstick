package main

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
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
		CommandAddress: listener.Addr().String(), File: file, DryRun: true,
	}
	if err := command.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	request := <-received
	if request.Command != daemon.CommandImportIndex ||
		request.IndexImport == nil || request.IndexImport.File != file || request.IndexImport.Year != 0 ||
		!request.IndexImport.DryRun {
		t.Fatalf("request = %+v", request)
	}

	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

func TestRetryReportsBrokenOutputAfterAcceptedRetry(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	request := make(chan daemon.Request, 1)
	go func() {
		defer close(request)

		conn, err := listener.Accept()
		if err != nil {
			return
		}

		defer func() { _ = conn.Close() }()

		_ = listener.Close()

		var got daemon.Request
		if json.NewDecoder(conn).Decode(&got) != nil {
			return
		}

		request <- got

		_, _ = io.WriteString(conn, `{"retried":1}`)
	}()

	closed, err := os.CreateTemp(t.TempDir(), "closed")
	if err != nil {
		t.Fatal(err)
	}

	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}

	stdout := os.Stdout
	defer func() { os.Stdout = stdout }()

	os.Stdout = closed

	cmd := failuresRetryCLI{Stage: "process", CommandAddress: listener.Addr().String()}
	if err := cmd.Run(t.Context()); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("retry error: %v", err)
	}

	if got := <-request; got.Command != daemon.CommandRetryFailures || got.Stage != "process" {
		t.Fatalf("request: %+v", got)
	}
}

func TestDaemonArgumentsBeforeDial(t *testing.T) {
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"failures", "list", "--limit=0"}, "--limit must be between"},
		{[]string{"failures", "list", "--limit=501"}, "--limit must be between"},
		{[]string{"failures", "list", "--limit=500"}, "connect to invalid"},
		{[]string{"index", "import"}, "selection is required"},
	} {
		got := failedCommand(t, append(test.args, "--command-address=invalid")...)
		if !strings.Contains(got, test.want) {
			t.Errorf("%v: %s", test.args, got)
		}
	}
}
