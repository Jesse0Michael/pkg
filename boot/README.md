# boot

Bootstrap Go services. The `boot` module wires together logging, config loading, context cancellation, [OpenTelemetry Go SDK](https://go.opentelemetry.io/otel/v1.37.0) linkage, and background runners so your `main` package stays focused on what matters.  
Uses [`context.WithCancelCause`](https://pkg.go.dev/context#WithCancelCause) to manage lifecycle and signal propagation.  
Uses `config.AppConfig`/`config.OpenTelemetryConfig` to standardize resource metadata and exporter setup.  
Uses `config.HealthConfig` to serve `/health` and `/metrics` on a separate port.

## Usage

```bash
go get github.com/jesse0michael/pkg/boot/v2
```

```go
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/jesse0michael/pkg/boot/v2"
	"github.com/jesse0michael/pkg/config"
	"github.com/jesse0michael/pkg/http/server"
)

type Config struct {
	config.AppConfig
	config.OpenTelemetryConfig
	config.HealthConfig
	Server server.Config
}

type Server struct {
	srv *server.Server
}

func (h *Server) Run(ctx context.Context, cfg Config) error {
	h.srv = server.New(cfg.Server, myRouter{})
	go func() {
		if err := h.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
		}
	}()
	return nil
}

func (h *Server) Close(ctx context.Context) error {
	return h.srv.Shutdown(ctx)
}

func main() {
	app := boot.NewApp[Config]()
	if err := app.Run(&Server{}); err != nil {
		os.Exit(1)
	}
}
```

## Lifecycle

1. Every runner's `Run` is called concurrently. `Run` should start its work (e.g. launch a server in a goroutine) and return; returning an error stops the app.
2. Once every `Run` has returned, the health server starts if the config has a `config.HealthConfig` field.
3. The app waits for SIGINT/SIGTERM, a runner error, or the health server failing to bind its port.
4. The health server shuts down, then every runner's `Close` is called, including after a failure, so `Close` must handle a runner whose `Run` failed partway.
5. OpenTelemetry providers are flushed and shut down.

Each `Close` and shutdown gets its own deadline of `AppConfig.ShutdownTimeout` (`SHUTDOWN_TIMEOUT`, default 10s) as its context.

`Run` returns the error that stopped the app, or nil on a signal.

## Health

Add a `config.HealthConfig` field to the app config to serve `/health` and `/metrics` on their own port:

| Env var | Default | Description |
|---|---|---|
| `HEALTH_PORT` | `9999` | Port for the health server |
| `HEALTH_TIMEOUT` | `5s` | Time allowed to read a request |
| `HEALTH_METRICS` | `true` | Serve Prometheus `/metrics` |

A runner that implements `handlers.HealthChecker` is included in `/health`, which returns 503 while any of them reports an error. Because the health server starts after every `Run` returns, `Healthy` can use dependencies the runner creates in `Run`:

```go
func (s *Server) Healthy(ctx context.Context) error {
	return s.db.PingContext(ctx)
}
```

To serve these on the application's own port instead, mount `handlers.HandleHealth` and `handlers.HandleMetrics` in the router.

## Options

`NewApp` accepts options to configure how the underlying `config.New[T]()` loads configuration.

| Option | Description |
|---|---|
| `WithConfigPrefix(prefix)` | Namespace env vars with a prefix (e.g. `MYAPP_HOST`) |
| `WithConfigFile(path)` | Load a JSON or YAML config file. Can be called multiple times; files are applied in order |

Configuration is loaded using the `config` package with the following precedence:

**`Init()` < struct defaults < env vars < config files (in order) < CLI args**

Fields tagged `arg:"--name"` or `arg:"--name,-n"` are set from the CLI arguments in `os.Args[1:]`; untagged fields are not flags. Config structs can implement `config.Initializer` to set dynamic initial values (e.g. `AppConfig` auto-populates name and version from build info). See the [config README](../config/README.md) for full details.

```go
app := boot.NewApp[Config](
    boot.WithConfigPrefix("MYAPP"),
    boot.WithConfigFile("config.yaml"),
)
```
