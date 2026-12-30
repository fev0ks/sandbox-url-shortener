package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/exitcode"
	"github.com/fev0ks/sandbox-url-shortener/services/analytics/internal/app"
)

func main() {
	os.Exit(run())
}

func run() int {
	// The app logger depends on config, so startup failures need their own.
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.String("service", "analytics"))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// Restore the default handling after the first signal, so that a second one
	// kills the process instead of waiting for the graceful shutdown.
	context.AfterFunc(ctx, stop)

	a, err := app.NewApp(ctx)
	if err != nil {
		log.Error("failed to init analytics", "error", err)
		return exitcode.Failure
	}
	if err := a.Run(ctx); err != nil {
		log.Error("analytics failed", "error", err)
		return exitcode.Failure
	}
	return exitcode.Success
}
