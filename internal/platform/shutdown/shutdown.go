// Package shutdown releases application resources within a deadline.
package shutdown

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"
)

const (
	// Timeout bounds a whole application shutdown. Keep it below the grace
	// period of the orchestrator, which kills the process afterwards.
	Timeout = 10 * time.Second

	// httpDrainTimeout is the share of Timeout given to in-flight requests, so
	// slow clients cannot consume the time needed to close other resources.
	httpDrainTimeout = 5 * time.Second
)

// Stack closes resources in the reverse order of their registration. The zero
// value is ready to use. It is not safe for concurrent use.
type Stack struct {
	closers []closer
}

type closer struct {
	name string
	fn   func(context.Context) error
}

// Add registers a resource. The name identifies it in errors returned by Close.
func (s *Stack) Add(name string, fn func(context.Context) error) {
	s.closers = append(s.closers, closer{name: name, fn: fn})
}

// Close closes every resource and joins their errors. One failure does not stop
// the rest, but once ctx is done the remaining resources are left to the OS.
func (s *Stack) Close(ctx context.Context) error {
	var errs []error
	for _, c := range slices.Backward(s.closers) {
		if err := ctx.Err(); err != nil {
			errs = append(errs, fmt.Errorf("close %s: skipped: %w", c.name, err))
			continue
		}
		if err := Within(ctx, func() error { return c.fn(ctx) }); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", c.name, err))
		}
	}
	return errors.Join(errs...)
}

// Within runs fn and stops waiting for it once ctx is done. It exists for Close
// methods that accept no context; an abandoned fn keeps running, so use it only
// when the process is about to exit.
func Within(ctx context.Context, fn func() error) error {
	done := make(chan error, 1)
	go func() { done <- fn() }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// HTTPServer drains in-flight requests and force-closes the connections that
// are still active after the drain timeout.
func HTTPServer(ctx context.Context, srv *http.Server) error {
	ctx, cancel := context.WithTimeout(ctx, httpDrainTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return errors.Join(fmt.Errorf("drain http server: %w", err), srv.Close())
	}
	return nil
}
