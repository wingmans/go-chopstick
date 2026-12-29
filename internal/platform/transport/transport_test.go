package transport

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func listenLocal(t *testing.T) net.Listener {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	return listener
}

func TestServerCancellationInterruptsIdleRequest(t *testing.T) {
	listener := listenLocal(t)
	address := listener.Addr().String()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, func(request []byte) []byte { return request }) }()

	idle, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = idle.Close() }()

	// A second completed exchange confirms the idle socket was accepted.
	response, err := Exchange(ctx, address, []byte("ping"))
	if err != nil || string(response) != "ping" {
		t.Fatalf("exchange %q: %v", response, err)
	}

	cancel()
	requireCanceled(t, done)
}

func TestClientCancellationInterruptsIdleResponse(t *testing.T) {
	listener := listenLocal(t)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		_, err := Exchange(ctx, listener.Addr().String(), []byte("ping"))
		done <- err
	}()

	peer, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = peer.Close() }()

	request, err := io.ReadAll(peer)
	if err != nil || string(request) != "ping" {
		t.Fatalf("request %q: %v", request, err)
	}

	cancel()
	requireCanceled(t, done)
}

func requireCanceled(t *testing.T, done <-chan error) {
	t.Helper()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation left a socket blocked")
	}
}
