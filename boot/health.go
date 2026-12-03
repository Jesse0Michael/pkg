package boot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/jesse0michael/pkg/config"
	"github.com/jesse0michael/pkg/http/handlers"
	"github.com/jesse0michael/pkg/http/server"
)

type healthRunner struct {
	cfg      config.HealthConfig
	checkers []handlers.HealthChecker
	server   *server.Server
}

func (h *healthRunner) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/health", handlers.HandleHealth(h.checkers...))
	if h.cfg.Metrics {
		mux.Handle("/metrics", handlers.HandleMetrics())
	}
	return mux
}

// Run binds the port before serving in the background, so a port that is
// already in use is returned as an error.
func (h *healthRunner) Run(ctx context.Context) error {
	h.server = server.New(server.Config{Port: h.cfg.HealthPort, Timeout: h.cfg.HealthTimeout}, h)
	listener, err := net.Listen("tcp", h.server.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen for health: %w", err)
	}

	go func() {
		if err := h.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.ErrorContext(ctx, "failed to serve health", "err", err)
		}
	}()
	return nil
}

func (h *healthRunner) Close(ctx context.Context) error {
	if h.server == nil {
		return nil
	}
	return h.server.Shutdown(ctx)
}
