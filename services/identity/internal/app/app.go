// Package app provides the composition root for the identity service binary.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/health"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/metrics"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/middleware"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/shutdown"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/telemetry"
	"github.com/fev0ks/sandbox-url-shortener/services/identity/internal/config"
)

const (
	corsHeaderAllowCredentials = "Access-Control-Allow-Credentials"
	corsHeaderAllowHeaders     = "Access-Control-Allow-Headers"
	corsHeaderAllowMethods     = "Access-Control-Allow-Methods"
	corsHeaderAllowOrigin      = "Access-Control-Allow-Origin"
	corsHeaderVary             = "Vary"

	corsAllowCredentialsValue = "true"
	corsAllowHeadersValue     = "Content-Type, X-CSRF-Token, X-Request-ID"
	corsAllowMethodsValue     = "GET, POST, DELETE, OPTIONS"
	corsVaryOriginValue       = "Origin"
)

// App is the composition root for the identity service.
type App struct {
	cfg     *config.Config
	log     *slog.Logger
	pool    *pgxpool.Pool
	di      *container
	srv     *http.Server
	closers shutdown.Stack
}

// NewApp initializes all dependencies in order and returns a ready-to-run App.
func NewApp(ctx context.Context) (*App, error) {
	a := &App{}
	if err := a.initConfig(ctx); err != nil {
		return nil, fmt.Errorf("init config: %w", err)
	}
	a.initLogger()
	if err := a.initTelemetry(ctx); err != nil {
		return nil, fmt.Errorf("init telemetry: %w", err)
	}
	if err := a.initDB(ctx); err != nil {
		return nil, fmt.Errorf("init db: %w", err)
	}
	a.initContainer()
	a.initHTTPServer()
	return a, nil
}

// Run starts the HTTP server and blocks until ctx is canceled or the
// server fails, then releases all resources. It returns nil only after a clean
// shutdown requested through ctx.
func (a *App) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", a.srv.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen: %w", err), a.Shutdown(ctx))
	}
	a.log.Info("identity starting", "port", a.cfg.AppPort)

	serveErr := make(chan error, 1)
	go func() { serveErr <- a.srv.Serve(ln) }()

	select {
	case err = <-serveErr:
		err = fmt.Errorf("serve http: %w", err)
	case <-ctx.Done():
		a.log.Info("shutdown signal received")
	}

	return errors.Join(err, a.Shutdown(ctx))
}

// Shutdown drains the HTTP server and closes all resources in LIFO
// order. It ignores the cancellation of ctx and is bounded by shutdown.Timeout.
func (a *App) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdown.Timeout)
	defer cancel()

	return errors.Join(
		shutdown.HTTPServer(ctx, a.srv),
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
	a.log = logger.New(a.cfg.LogLevel, "identity", a.cfg.Env)
}

func (a *App) initTelemetry(ctx context.Context) error {
	stopTracing, err := telemetry.InitTracing(ctx, telemetry.Config{
		ServiceName:  "identity",
		Environment:  a.cfg.Env,
		OTLPEndpoint: a.cfg.OTLPEndpoint,
	})
	if err != nil {
		return err
	}
	a.closers.Add("tracing", stopTracing)
	return nil
}

func (a *App) initDB(ctx context.Context) error {
	poolCfg, err := pgxpool.ParseConfig(a.cfg.DBDSN)
	if err != nil {
		return fmt.Errorf("parse DB_DSN: %w", err)
	}
	poolCfg.MaxConns = a.cfg.DBMaxConns
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("create db pool: %w", err)
	}
	a.pool = pool
	a.closers.Add("postgres", func(context.Context) error { pool.Close(); return nil })
	return nil
}

func (a *App) initContainer() {
	a.di = newContainer(a.cfg, a.log, a.pool)
}

func (a *App) initHTTPServer() {
	mux := http.NewServeMux()
	mux.Handle("GET /health/live", health.LiveHandler())
	mux.Handle("GET /health/ready", health.ReadyHandler(func(ctx context.Context) error {
		return a.pool.Ping(ctx)
	}))
	mux.Handle("GET /metrics", metrics.Handler())
	a.di.authHandler.Register(mux)

	handler := middleware.Compose(mux,
		middleware.RequestID,
		middleware.CorrelationID,
		telemetry.HTTPMiddleware("identity"),
		metrics.HTTPMiddleware("identity"),
		middleware.Logging(a.log),
		middleware.Recovery(a.log), // inside observability so panics are counted as 500s
		a.cors(),
	)

	a.srv = &http.Server{
		Addr:         ":" + a.cfg.AppPort,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
		// net/http reports panics that Recovery cannot see here.
		ErrorLog: slog.NewLogLogger(a.log.Handler(), slog.LevelError),
	}
}

func (a *App) cors() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == a.cfg.WebOrigin {
				w.Header().Set(corsHeaderAllowOrigin, origin)
				w.Header().Set(corsHeaderAllowCredentials, corsAllowCredentialsValue)
				w.Header().Set(corsHeaderVary, corsVaryOriginValue)
				w.Header().Set(corsHeaderAllowHeaders, corsAllowHeadersValue)
				w.Header().Set(corsHeaderAllowMethods, corsAllowMethodsValue)
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
