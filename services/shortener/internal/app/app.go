// Package app provides the composition root for the shortener service binary.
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
	"github.com/redis/go-redis/v9"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/shutdown"
	"github.com/fev0ks/sandbox-url-shortener/internal/platform/telemetry"
	"github.com/fev0ks/sandbox-url-shortener/services/shortener/internal/config"
)

// App is the composition root for the shortener service.
type App struct {
	cfg     *config.Config
	log     *slog.Logger
	pool    *pgxpool.Pool
	redis   *redis.Client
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
	if err := a.initRedis(ctx); err != nil {
		return nil, fmt.Errorf("init redis: %w", err)
	}
	a.initContainer(ctx)
	a.initHTTPServer()

	return a, nil
}

func (a *App) initContainer(ctx context.Context) {
	a.di = newContainer(context.WithoutCancel(ctx), a.cfg, a.log, a.pool, a.redis)
	if a.di.visitCloser != nil {
		a.closers.Add("link.visited publisher", a.di.visitCloser.Close)
	}
}

// initRedis creates the Redis client and verifies connectivity at boot.
// A failed PING is fatal: we'd rather know now than discover the cache is
// dead on the first redirect. The client itself stays graceful at runtime
// — service-layer code logs and degrades to PostgreSQL on transient errors.
func (a *App) initRedis(ctx context.Context) error {
	client := redis.NewClient(&redis.Options{
		Addr: a.cfg.RedisAddr,
		DB:   a.cfg.RedisDB,
	})
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		if closeErr := client.Close(); closeErr != nil {
			a.log.Warn("redis close after failed ping", "error", closeErr)
		}
		return fmt.Errorf("redis ping %s: %w", a.cfg.RedisAddr, err)
	}
	a.redis = client
	a.closers.Add("redis", func(context.Context) error { return client.Close() })
	return nil
}

// Run starts the HTTP server and blocks until ctx is canceled or the
// server fails, then releases all resources. It returns nil only after a clean
// shutdown requested through ctx.
func (a *App) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", a.srv.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen: %w", err), a.Shutdown(ctx))
	}
	a.log.Info("shortener starting", "port", a.cfg.AppPort)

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
	a.log = logger.New(a.cfg.LogLevel, "shortener", a.cfg.Env)
}

func (a *App) initTelemetry(ctx context.Context) error {
	stopTracing, err := telemetry.InitTracing(ctx, telemetry.Config{
		ServiceName:  "shortener",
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

func (a *App) initHTTPServer() {
	a.srv = &http.Server{
		Addr:         ":" + a.cfg.AppPort,
		Handler:      a.buildRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
		// net/http reports panics that Recovery cannot see here.
		ErrorLog: slog.NewLogLogger(a.log.Handler(), slog.LevelError),
	}
}
