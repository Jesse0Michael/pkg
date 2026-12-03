package boot

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/jesse0michael/pkg/config"
	"github.com/jesse0michael/pkg/http/handlers"
	"github.com/jesse0michael/pkg/logger"
)

// Runner is a unit of work started and stopped with the App.
type Runner[T any] interface {
	// Run starts the work and returns once it is running.
	Run(ctx context.Context, cfg T) error
	// Close releases the runner's resources before ctx's deadline, even if its Run failed.
	Close(ctx context.Context) error
}

type App[T any] struct {
	ctx             context.Context
	cancel          context.CancelCauseFunc
	cfg             T
	closers         []func(context.Context) error
	shutdownTimeout time.Duration
}

func NewApp[T any](opts ...Option) *App[T] {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	ctx, cancel := Context()
	cfg, err := config.New[T](o.configOpts...)

	loggerCfg, _ := structHas[logger.Config](cfg)
	logger.NewLogger(loggerCfg)

	if err != nil {
		slog.ErrorContext(ctx, "failed to load config", "err", err)
		cancel(err)
	}

	app := &App[T]{
		ctx:    ctx,
		cancel: cancel,
		cfg:    cfg,
	}

	appConfig, hasApp := structHas[config.AppConfig](cfg)
	app.shutdownTimeout = appConfig.ShutdownTimeout
	otelConfig, hasOtel := structHas[config.OpenTelemetryConfig](cfg)
	if hasApp && hasOtel {
		res, lp, tp, mp, err := SetupOpenTelemetry(ctx, appConfig, otelConfig)
		if err != nil {
			cancel(err)
		} else {
			app.closers = append(app.closers, lp.Shutdown, tp.Shutdown, mp.Shutdown)
			slog.InfoContext(ctx, "OpenTelemetry initialized", "resource", res)
		}
	}

	return app
}

func (a *App[T]) Context() context.Context {
	return a.ctx
}

func (a *App[T]) Cancel(cause error) {
	a.cancel(cause)
}

func (a *App[T]) Run(runners ...Runner[T]) error {
	if a.ctx.Err() != nil {
		return context.Cause(a.ctx)
	}

	healthCfg, hasHealth := structHas[config.HealthConfig](a.cfg)
	health := &healthRunner{cfg: healthCfg}

	var wg sync.WaitGroup
	for _, runner := range runners {
		if checker, ok := runner.(handlers.HealthChecker); ok {
			health.checkers = append(health.checkers, checker)
		}
		wg.Add(1)
		go func(r Runner[T]) {
			defer wg.Done()
			if err := r.Run(a.ctx, a.cfg); err != nil {
				a.cancel(err)
			}
		}(runner)
	}
	wg.Wait()

	if hasHealth {
		if err := health.Run(a.ctx); err != nil {
			a.cancel(err)
		}
	}

	<-a.ctx.Done()
	err := context.Cause(a.ctx)
	if errors.Is(err, context.Canceled) {
		err = nil
	}
	if err != nil {
		slog.Error("app done with error", "err", err)
	}

	healthCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
	if closeErr := health.Close(healthCtx); closeErr != nil {
		slog.Error("failed to close health", "err", closeErr)
	}
	cancel()

	for _, r := range runners {
		closeCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
		if closeErr := r.Close(closeCtx); closeErr != nil {
			slog.Error("failed to close runner", "err", closeErr)
		}
		cancel()
	}

	for _, shutdown := range a.closers {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
		if err := shutdown(shutdownCtx); err != nil {
			slog.Error("failed to shutdown", "err", err)
		}
		cancel()
	}

	slog.Info("exiting")
	return err
}
