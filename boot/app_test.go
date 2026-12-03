package boot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jesse0michael/pkg/config"
)

type testRunner struct {
	run       func(cancel context.CancelCauseFunc) error
	healthErr error
	name      string
	cancel    context.CancelCauseFunc
	record    func(event string)
}

func (r *testRunner) Run(_ context.Context, _ any) error {
	return r.run(r.cancel)
}

func (r *testRunner) Close(ctx context.Context) error {
	if _, ok := ctx.Deadline(); ok {
		r.record(r.name + " close with deadline")
	}
	return nil
}

func (r *testRunner) Healthy(_ context.Context) error {
	return r.healthErr
}

func TestApp_Run(t *testing.T) {
	tests := []struct {
		name       string
		startCause error
		health     bool
		runners    []*testRunner
		wantEvents []string
		wantErr    error
	}{
		{
			name: "clean shutdown closes runners then providers",
			runners: []*testRunner{
				{run: func(cancel context.CancelCauseFunc) error {
					cancel(nil)
					return nil
				}},
			},
			wantEvents: []string{"test-runner-0 close with deadline", "provider shutdown with deadline"},
		},
		{
			name: "runner failing to start closes the serving runner and providers",
			runners: []*testRunner{
				{run: func(_ context.CancelCauseFunc) error { return nil }},
				{run: func(_ context.CancelCauseFunc) error { return errors.New("test-error") }},
			},
			wantEvents: []string{"test-runner-0 close with deadline", "test-runner-1 close with deadline", "provider shutdown with deadline"},
			wantErr:    errors.New("test-error"),
		},
		{
			name:       "startup failure before run returns without closing runners",
			startCause: errors.New("test-config-error"),
			runners: []*testRunner{
				{run: func(_ context.CancelCauseFunc) error { return nil }},
			},
			wantEvents: nil,
			wantErr:    errors.New("test-config-error"),
		},
		{
			name:   "health server reports healthy runners",
			health: true,
			runners: []*testRunner{
				{run: func(_ context.CancelCauseFunc) error { return nil }},
			},
			wantEvents: []string{`health 200 {"message": "Health OK"}`, "test-runner-0 close with deadline", "provider shutdown with deadline"},
		},
		{
			name:   "health server reports an unhealthy runner",
			health: true,
			runners: []*testRunner{
				{run: func(_ context.CancelCauseFunc) error { return nil }},
				{run: func(_ context.CancelCauseFunc) error { return nil }, healthErr: errors.New("test-error")},
			},
			wantEvents: []string{`health 503 {"message": "Health Unavailable"}`, "test-runner-0 close with deadline", "test-runner-1 close with deadline", "provider shutdown with deadline"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			var events []string
			record := func(event string) {
				mu.Lock()
				defer mu.Unlock()
				events = append(events, event)
			}

			ctx, cancel := context.WithCancelCause(t.Context())
			if tt.startCause != nil {
				cancel(tt.startCause)
			}

			app := &App[any]{
				ctx:             ctx,
				cfg:             struct{}{},
				cancel:          cancel,
				shutdownTimeout: time.Second,
				closers: []func(context.Context) error{
					func(ctx context.Context) error {
						if _, ok := ctx.Deadline(); ok {
							record("provider shutdown with deadline")
						}
						return nil
					},
				},
			}

			if tt.health {
				port := freePort(t)
				app.cfg = struct{ Health config.HealthConfig }{Health: config.HealthConfig{HealthPort: port}}
				go func() {
					record(probeHealth(t, port))
					cancel(nil)
				}()
			}

			runners := make([]Runner[any], len(tt.runners))
			for i, r := range tt.runners {
				r.name = fmt.Sprintf("test-runner-%d", i)
				r.cancel = cancel
				r.record = record
				runners[i] = r
			}

			err := app.Run(runners...)

			if !reflect.DeepEqual(events, tt.wantEvents) {
				t.Errorf("events = %v, want %v", events, tt.wantEvents)
			}
			if !reflect.DeepEqual(err, tt.wantErr) {
				t.Errorf("Run() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("failed to find a free port: %v", err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

// probeHealth waits for the health server to accept connections, since it
// starts only after every runner's Run returns.
func probeHealth(t *testing.T, port int) string {
	t.Helper()
	url := fmt.Sprintf("http://localhost:%d/health", port)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return fmt.Sprintf("health %d %s", resp.StatusCode, body)
	}
	return "health unreachable"
}
