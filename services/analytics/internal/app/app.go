package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	chdriver "github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	platformclickhouse "github.com/fev0ks/sandbox-url-shortener/internal/platform/clickhouse"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/health"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/metrics"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/middleware"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/shutdown"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/telemetry"
	"github.com/fev0ks/sandbox-url-shortener/services/analytics/internal/config"
	clickhouserepo "github.com/fev0ks/sandbox-url-shortener/services/analytics/internal/repository/clickhouse"
	"github.com/fev0ks/sandbox-url-shortener/services/analytics/internal/service"
	statshandler "github.com/fev0ks/sandbox-url-shortener/services/analytics/internal/transport/http/stdlib/stats"
)

// App is the composition root for the analytics binary.
type App struct {
	cfg        *config.Config
	log        *slog.Logger
	srv        *http.Server
	clickhouse chdriver.Conn
	stats      *statshandler.Handler
	closers    shutdown.Stack
	consumers  []Consumer

	consumersStarted bool
}

// NewApp initializes all dependencies and returns a ready-to-run analytics App.
func NewApp(ctx context.Context) (*App, error) {
	a := &App{}

	if err := a.initConfig(ctx); err != nil {
		return nil, fmt.Errorf("init config: %w", err)
	}
	a.initLogger()
	if err := a.initTelemetry(ctx); err != nil {
		return nil, fmt.Errorf("init telemetry: %w", err)
	}
	if err := a.initClickHouse(ctx); err != nil {
		return nil, fmt.Errorf("init clickhouse: %w", err)
	}
	a.initStats()
	if err := a.initConsumers(ctx); err != nil {
		return nil, fmt.Errorf("init consumers: %w", err)
	}
	a.initHTTPServer()

	return a, nil
}

// Run starts the admin HTTP server and the consumers and blocks until ctx is
// canceled or the server fails, then releases all resources. It returns nil
// only after a clean shutdown requested through ctx.
func (a *App) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", a.srv.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen: %w", err), a.Shutdown(ctx))
	}
	a.log.Info("analytics admin starting", "port", a.cfg.AdminPort)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	a.startConsumers(ctx)

	serveErr := make(chan error, 1)
	go func() { serveErr <- a.srv.Serve(ln) }()

	select {
	case err = <-serveErr:
		err = fmt.Errorf("serve http: %w", err)
		cancel() // consumers watch ctx and must stop together with the server
	case <-ctx.Done():
		a.log.Info("shutdown signal received")
	}

	return errors.Join(err, a.Shutdown(ctx))
}

// Shutdown drains the HTTP server, waits for the consumers, and closes all
// resources in LIFO order. It ignores the cancellation of ctx and is bounded by
// shutdown.Timeout.
func (a *App) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdown.Timeout)
	defer cancel()

	return errors.Join(
		shutdown.HTTPServer(ctx, a.srv),
		a.waitConsumers(ctx),
		a.closers.Close(ctx),
	)
}

func (a *App) initConfig(ctx context.Context) error {
	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}
	a.cfg = cfg
	return nil
}

func (a *App) initLogger() {
	a.log = logger.New(a.cfg.LogLevel, "analytics", a.cfg.Env)
}

func (a *App) initTelemetry(ctx context.Context) error {
	stopTracing, err := telemetry.InitTracing(ctx, telemetry.Config{
		ServiceName:  "analytics",
		Environment:  a.cfg.Env,
		OTLPEndpoint: a.cfg.OTLPEndpoint,
	})
	if err != nil {
		return err
	}
	a.closers.Add("tracing", stopTracing)
	return nil
}

func (a *App) initConsumers(ctx context.Context) error {
	sink := clickhouserepo.NewLinkVisitSink(a.clickhouse)
	linkVisited, err := newLinkVisitedConsumerWithSink(ctx, a.cfg, a.log, sink)
	if err != nil {
		return err
	}
	if linkVisited != nil {
		a.consumers = append(a.consumers, linkVisited)
		a.closers.Add("link.visited consumer", func(context.Context) error { return linkVisited.Close() })
	}
	return nil
}

func (a *App) initClickHouse(ctx context.Context) error {
	checkCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	conn, err := platformclickhouse.Open(
		checkCtx,
		a.cfg.ClickHouseAddr,
		a.cfg.ClickHouseDatabase,
		a.cfg.ClickHouseUsername,
		a.cfg.ClickHousePassword,
	)
	if err != nil {
		return err
	}

	a.clickhouse = conn
	a.closers.Add("clickhouse", func(context.Context) error { return conn.Close() })
	return nil
}

func (a *App) initStats() {
	repo := clickhouserepo.NewLinkStatsRepo(a.clickhouse)
	svc := service.NewLinkStatsService(repo, a.log)
	a.stats = statshandler.NewHandler(svc, a.log)
}

func (a *App) startConsumers(ctx context.Context) {
	a.consumersStarted = true
	for _, consumer := range a.consumers {
		consumer.Start(ctx)
	}
}

func (a *App) initHTTPServer() {
	mux := http.NewServeMux()
	mux.Handle("GET /health/live", health.LiveHandler())
	mux.Handle("GET /health/ready", health.ReadyHandler(a.consumersReady))
	mux.Handle("GET /metrics", metrics.Handler())
	a.stats.Register(mux)

	handler := middleware.Compose(mux,
		middleware.RequestID,
		middleware.CorrelationID,
		telemetry.HTTPMiddleware("analytics"),
		metrics.HTTPMiddleware("analytics"),
		middleware.Logging(a.log),
		middleware.Recovery(a.log), // inside observability so panics are counted as 500s
	)

	a.srv = &http.Server{
		Addr:         ":" + a.cfg.AdminPort,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
		// net/http reports panics that Recovery cannot see here.
		ErrorLog: slog.NewLogLogger(a.log.Handler(), slog.LevelError),
	}
}

func (a *App) consumersReady(ctx context.Context) error {
	if a.clickhouse != nil {
		if err := a.clickhouse.Ping(ctx); err != nil {
			return fmt.Errorf("clickhouse not ready: %w", err)
		}
	}
	for _, consumer := range a.consumers {
		if err := consumer.Ready(ctx); err != nil {
			return fmt.Errorf("%s consumer not ready: %w", consumer.Name(), err)
		}
	}
	return nil
}

// waitConsumers blocks until every started consumer has stopped or ctx is done.
func (a *App) waitConsumers(ctx context.Context) error {
	if !a.consumersStarted {
		return nil
	}
	for _, consumer := range a.consumers {
		done := consumer.Done()
		if done == nil {
			continue
		}
		select {
		case <-done:
		case <-ctx.Done():
			return fmt.Errorf("wait for %s consumer: %w", consumer.Name(), ctx.Err())
		}
	}
	return nil
}
