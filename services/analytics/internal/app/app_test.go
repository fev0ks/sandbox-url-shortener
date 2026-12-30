package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/services/analytics/internal/config"
)

const runTestTimeout = 5 * time.Second

// newRunTestApp returns an App without external dependencies, serving on addr.
func newRunTestApp(t *testing.T, addr string) (a *App, closed *bool) {
	t.Helper()
	closed = new(bool)
	a = &App{
		cfg: &config.Config{},
		log: logger.NewWithWriter(io.Discard, "INFO", "analytics", "test"),
		srv: &http.Server{Addr: addr, ReadHeaderTimeout: time.Second},
	}
	a.closers.Add("probe", func(context.Context) error { *closed = true; return nil })
	return a, closed
}

func waitRun(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(runTestTimeout):
		t.Fatal("Run did not return")
		return nil
	}
}

func TestRun_ReturnsErrorWhenPortIsTaken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	a, closed := newRunTestApp(t, ln.Addr().String())
	// Never started, so waiting for it would exhaust the shutdown timeout.
	a.consumers = []Consumer{&ctxBoundConsumer{done: make(chan struct{})}}

	done := make(chan error, 1)
	go func() { done <- a.Run(context.Background()) }()

	if err := waitRun(t, done); err == nil {
		t.Fatal("Run returned nil, want a serve error")
	}
	if !*closed {
		t.Error("resources were not closed after the server failed")
	}
}

func TestRun_ReturnsErrorWhenServerFails(t *testing.T) {
	a, closed := newRunTestApp(t, "127.0.0.1:0")
	// The consumer stops only when its context is canceled, like the real loop. The
	// test timeout is shorter than the shutdown timeout, so a leaked ctx fails it.
	a.consumers = []Consumer{&ctxBoundConsumer{done: make(chan struct{})}}
	// Serve returns immediately on a server that is already closed.
	if err := a.srv.Close(); err != nil {
		t.Fatalf("close server: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- a.Run(context.Background()) }()

	if err := waitRun(t, done); err == nil {
		t.Fatal("Run returned nil, want a serve error")
	}
	if !*closed {
		t.Error("resources were not closed after the server failed")
	}
}

func TestRun_ReturnsErrorWhenCloserFails(t *testing.T) {
	a, _ := newRunTestApp(t, "127.0.0.1:0")
	errClose := errors.New("close failed")
	a.closers.Add("broken", func(context.Context) error { return errClose })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()

	if err := waitRun(t, done); !errors.Is(err, errClose) {
		t.Fatalf("Run error = %v, want %v", err, errClose)
	}
}

func TestRun_ReturnsNilOnShutdown(t *testing.T) {
	a, closed := newRunTestApp(t, "127.0.0.1:0")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatalf("Run error = %v, want nil on graceful shutdown", err)
	}
	if !*closed {
		t.Error("resources were not closed on shutdown")
	}
}

type ctxBoundConsumer struct{ done chan struct{} }

func (c *ctxBoundConsumer) Name() string { return "ctx-bound" }

func (c *ctxBoundConsumer) Start(ctx context.Context) {
	go func() {
		<-ctx.Done()
		close(c.done)
	}()
}

func (c *ctxBoundConsumer) Ready(context.Context) error { return nil }

func (c *ctxBoundConsumer) Done() <-chan struct{} { return c.done }

func (c *ctxBoundConsumer) Close() error { return nil }
