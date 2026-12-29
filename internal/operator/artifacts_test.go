package operator

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestArtifactShutdownDrainsOrClosesHeldRequest(t *testing.T) {
	for _, name := range []string{"drain", "timeout"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}

			held := make(chan struct{})
			release := make(chan struct{})
			stopping := make(chan struct{})
			server := &http.Server{
				ReadHeaderTimeout: time.Second,
				Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					close(held)

					select {
					case <-release:
						w.WriteHeader(http.StatusNoContent)
					case <-r.Context().Done():
					}
				}),
			}
			server.RegisterOnShutdown(func() { close(stopping) })

			done := make(chan error, 1)
			go func() { done <- serveArtifactHTTP(ctx, server, listener) }()

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+listener.Addr().String(), nil)
			if err != nil {
				t.Fatal(err)
			}

			status := make(chan int, 1)

			go func() {
				response, err := http.DefaultClient.Do(req)
				if err != nil {
					status <- 0

					return
				}

				_ = response.Body.Close()

				status <- response.StatusCode
			}()

			select {
			case <-held:
			case <-time.After(3 * time.Second):
				t.Fatal("request did not reach viewer")
			}

			cancel()
			<-stopping

			if name == "drain" {
				select {
				case err := <-done:
					t.Fatalf("viewer returned with an active request: %v", err)
				case <-time.After(50 * time.Millisecond):
					close(release)
				}

				if err := <-done; err != nil || <-status != http.StatusNoContent {
					t.Fatalf("request did not finish gracefully: %v", err)
				}

				return
			}

			if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("shutdown timeout lost: %v", err)
			}

			select {
			case code := <-status:
				if code != 0 {
					t.Fatalf("blocked request completed with %d", code)
				}
			case <-time.After(time.Second):
				t.Fatal("timed-out connection still open")
			}
		})
	}
}
