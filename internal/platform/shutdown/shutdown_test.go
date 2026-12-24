package shutdown

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestStack_ClosesInReverseOrderDespiteErrors(t *testing.T) {
	errMiddle := errors.New("middle failed")
	var order []string
	var s Stack
	for _, c := range []struct {
		name string
		err  error
	}{{"first", nil}, {"middle", errMiddle}, {"last", nil}} {
		s.Add(c.name, func(context.Context) error {
			order = append(order, c.name)
			return c.err
		})
	}

	err := s.Close(context.Background())

	if want := []string{"last", "middle", "first"}; !slices.Equal(order, want) {
		t.Errorf("close order = %v, want %v", order, want)
	}
	if !errors.Is(err, errMiddle) || !strings.Contains(err.Error(), "close middle") {
		t.Errorf("error = %v, want it to wrap %v and name the resource", err, errMiddle)
	}
}

func TestStack_DoesNotHangOnBlockedCloser(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	firstClosed := false

	var s Stack
	s.Add("first", func(context.Context) error { firstClosed = true; return nil })
	s.Add("stuck", func(context.Context) error { <-block; return nil })

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- s.Close(ctx) }()

	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want DeadlineExceeded", err)
		}
		for _, want := range []string{"close stuck", "close first: skipped"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to contain %q", err, want)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not respect the deadline")
	}
	if firstClosed {
		t.Error("a closer ran after the deadline")
	}
}

func TestStack_EmptyIsNoop(t *testing.T) {
	var s Stack
	if err := s.Close(context.Background()); err != nil {
		t.Fatalf("Close error = %v, want nil", err)
	}
}
