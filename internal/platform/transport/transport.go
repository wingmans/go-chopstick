// Package transport exchanges one request and response per TCP connection.
package transport

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

const requestTimeout = 5 * time.Second

// Server listens for local command requests.
type Server struct {
	address string
}

// NewServer prepares a request server at the given TCP address.
func NewServer(address string) *Server {
	return &Server{address: address}
}

// Start serves one request per TCP connection until the context ends.
func (s *Server) Start(
	ctx context.Context,
	handler func([]byte) []byte,
) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to bind transport: %w", err)
	}

	return serve(ctx, listener, handler)
}

func serve(ctx context.Context, listener net.Listener, handler func([]byte) []byte) error {
	var handlers sync.WaitGroup
	defer handlers.Wait()

	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()

	for {
		connection, acceptErr := listener.Accept()
		if acceptErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			continue
		}

		handlers.Go(func() { handleConnection(ctx, connection, handler) })
	}
}

func handleConnection(ctx context.Context, connection net.Conn, handler func([]byte) []byte) {
	defer func() { _ = connection.Close() }()

	stop := context.AfterFunc(ctx, func() { _ = connection.Close() })
	defer stop()

	if err := connection.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return
	}

	request, err := io.ReadAll(io.LimitReader(connection, 64*1024))
	if err != nil || ctx.Err() != nil {
		return
	}

	_, _ = connection.Write(handler(request))
}

// Exchange sends one request over TCP and reads the response through EOF.
func Exchange(ctx context.Context, address string, payload []byte) ([]byte, error) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, requestTimeout)
		defer cancel()
	}

	connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", address, err)
	}
	defer func() { _ = connection.Close() }()

	stop := context.AfterFunc(ctx, func() { _ = connection.Close() })
	defer stop()

	response, err := exchange(ctx, connection, payload)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return response, err
}

func exchange(ctx context.Context, connection net.Conn, payload []byte) ([]byte, error) {
	if deadline, ok := ctx.Deadline(); ok {
		if err := connection.SetDeadline(deadline); err != nil {
			return nil, fmt.Errorf("set request deadline: %w", err)
		}
	}

	if _, err := connection.Write(payload); err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}

	tcpConnection, ok := connection.(*net.TCPConn)
	if ok {
		if err := tcpConnection.CloseWrite(); err != nil {
			return nil, fmt.Errorf("finish request: %w", err)
		}
	}

	encoded, err := io.ReadAll(connection)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return encoded, nil
}
