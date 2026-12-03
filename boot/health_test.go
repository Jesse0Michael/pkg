package boot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jesse0michael/pkg/config"
	"github.com/jesse0michael/pkg/http/handlers"
)

type mockHealthChecker struct {
	err error
}

func (m *mockHealthChecker) Healthy(_ context.Context) error {
	return m.err
}

func TestHealthRunner_Routes(t *testing.T) {
	tests := []struct {
		name        string
		health      *healthRunner
		path        string
		wantCode    int
		wantBody    string
		wantAnyBody bool
	}{
		{
			name:     "health",
			health:   &healthRunner{},
			path:     "/health",
			wantCode: http.StatusOK,
			wantBody: `{"message": "Health OK"}`,
		},
		{
			name:     "health with failing checker",
			health:   &healthRunner{checkers: []handlers.HealthChecker{&mockHealthChecker{}, &mockHealthChecker{err: errors.New("test-error")}}},
			path:     "/health",
			wantCode: http.StatusServiceUnavailable,
			wantBody: `{"message": "Health Unavailable"}`,
		},
		{
			name:        "metrics enabled",
			health:      &healthRunner{cfg: config.HealthConfig{Metrics: true}},
			path:        "/metrics",
			wantCode:    http.StatusOK,
			wantAnyBody: true,
		},
		{
			name:     "metrics disabled",
			health:   &healthRunner{},
			path:     "/metrics",
			wantCode: http.StatusNotFound,
			wantBody: "404 page not found\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)

			tt.health.Routes().ServeHTTP(w, req)

			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			// Metrics output depends on process state, so only its presence is checked.
			if tt.wantAnyBody {
				if w.Body.Len() == 0 {
					t.Error("body is empty")
				}
				return
			}
			if w.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", w.Body.String(), tt.wantBody)
			}
		})
	}
}
