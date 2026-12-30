package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/eventing"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/metrics"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/shutdown"
	"github.com/fev0ks/sandbox-url-shortener/services/shortener/internal/service"
)

const (
	linkVisitPublishQueueSize = 256
	linkVisitPublishTimeout   = 2 * time.Second

	// linkVisitCloseTimeout bounds the whole Close. Visits are best-effort, so
	// an unavailable Kafka must not hold back the process shutdown.
	linkVisitCloseTimeout = 3 * time.Second
)

type syncLinkVisitPublisher interface {
	service.LinkVisitPublisher
	Close() error
}

type asyncLinkVisitPublisher struct {
	log    *slog.Logger
	base   syncLinkVisitPublisher
	queue  chan queuedLinkVisit
	once   sync.Once
	stopCh chan struct{}      // closed to stop accepting events and start draining
	abort  context.CancelFunc // cancels in-flight and remaining publishes
	done   chan struct{}      // closed when the worker has exited
}

type queuedLinkVisit struct {
	event       *eventing.LinkVisited
	spanContext oteltrace.SpanContext
}

func newAsyncLinkVisitPublisher(ctx context.Context, log *slog.Logger, base syncLinkVisitPublisher) *asyncLinkVisitPublisher {
	runCtx, abort := context.WithCancel(context.WithoutCancel(ctx))
	p := &asyncLinkVisitPublisher{
		log:    log,
		base:   base,
		queue:  make(chan queuedLinkVisit, linkVisitPublishQueueSize),
		stopCh: make(chan struct{}),
		abort:  abort,
		done:   make(chan struct{}),
	}

	go p.run(runCtx)

	return p
}

func (p *asyncLinkVisitPublisher) PublishLinkVisited(ctx context.Context, event *eventing.LinkVisited) error {
	if event == nil {
		return fmt.Errorf("link.visited event is nil")
	}

	select {
	case <-p.stopCh:
		return fmt.Errorf("async link publisher is closed")
	case p.queue <- queuedLinkVisit{
		event:       event,
		spanContext: oteltrace.SpanContextFromContext(ctx),
	}:
		return nil
	default:
		return fmt.Errorf("async link publisher queue is full")
	}
}

// Close publishes the queued events and closes the base publisher. Events that
// do not fit into linkVisitCloseTimeout or ctx are dropped and counted.
func (p *asyncLinkVisitPublisher) Close(ctx context.Context) error {
	var err error

	p.once.Do(func() {
		ctx, cancel := context.WithTimeout(ctx, linkVisitCloseTimeout)
		defer cancel()
		defer p.abort()

		// Signal shutdown via stopCh only; do NOT close(p.queue) —
		// sending on a closed channel panics, and concurrent PublishLinkVisited
		// callers could hit that race.
		close(p.stopCh)

		select {
		case <-p.done:
		case <-ctx.Done():
			p.abort()
			<-p.done
			err = fmt.Errorf("drain link.visited queue: %w", ctx.Err())
		}
		err = errors.Join(err, shutdown.Within(ctx, p.base.Close))
	})

	return err
}

func (p *asyncLinkVisitPublisher) publish(baseCtx context.Context, tracer oteltrace.Tracer, item queuedLinkVisit) {
	parentCtx := baseCtx
	if item.spanContext.IsValid() {
		parentCtx = oteltrace.ContextWithSpanContext(parentCtx, item.spanContext)
	}

	publishCtx, cancel := context.WithTimeout(parentCtx, linkVisitPublishTimeout)
	publishCtx, span := tracer.Start(publishCtx, "shortener.link.visited.publish")
	span.SetAttributes(
		attribute.String("event.id", item.event.EventID),
		attribute.String("link.id", item.event.LinkID),
		attribute.String("link.short_code", item.event.ShortCode),
	)

	err := p.base.PublishLinkVisited(publishCtx, item.event)
	cancel()
	if err != nil {
		metrics.ObserveLinkVisitPublish("shortener", "dispatch_failed")
		p.log.Warn("async link.visited publish failed",
			"operation", "publish_link_visited",
			"error_kind", "publish_failed",
			"error", err,
			"event_id", item.event.EventID,
			"link_id", item.event.LinkID,
			"short_code", item.event.ShortCode,
		)
		span.RecordError(err)
		span.SetStatus(codes.Error, "publish_failed")
		span.End()
		return
	}
	metrics.ObserveLinkVisitPublish("shortener", "dispatch_success")
	span.SetStatus(codes.Ok, "")
	span.End()
}

func (p *asyncLinkVisitPublisher) run(baseCtx context.Context) {
	defer close(p.done)

	tracer := otel.Tracer("shortener.async.publisher")

	for {
		select {
		case <-p.stopCh:
			p.drain(baseCtx, tracer)
			return
		case item := <-p.queue:
			p.publish(baseCtx, tracer, item)
		}
	}
}

func (p *asyncLinkVisitPublisher) drain(baseCtx context.Context, tracer oteltrace.Tracer) {
	dropped := 0
	defer func() {
		if dropped > 0 {
			p.log.Warn("link.visited events dropped on shutdown",
				"operation", "publish_link_visited",
				"error_kind", "drain_timeout",
				"dropped", dropped,
			)
		}
	}()

	for {
		select {
		case item := <-p.queue:
			if baseCtx.Err() != nil {
				metrics.ObserveLinkVisitPublish("shortener", "dropped")
				dropped++
				continue
			}
			p.publish(baseCtx, tracer, item)
		default:
			return
		}
	}
}
