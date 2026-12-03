package handlers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandleHandleNotFound(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "http://www.example.com/invalid-page", nil)

	HandleNotFound().ServeHTTP(w, req)

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusNotFound {
		t.Errorf("HTTP status code should match\n\tExpected: %d\n\tReceived: %d", http.StatusNotFound, result.StatusCode)
	}

	expected := `{"errors":[{"message":"page not found"}]}`
	if w.Body.String() != expected {
		t.Errorf("Body should match\n\tExpected: %s\n\tReceived: %s", expected, w.Body.String())
	}
}

func TestHandleNotAllowed(t *testing.T) {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "http://www.example.com/invalid-request-method", nil)

	HandleNotAllowed().ServeHTTP(w, req)

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf(
			"HTTP status code should match\n\tExpected: %d\n\tReceived: %d",
			http.StatusMethodNotAllowed,
			result.StatusCode,
		)
	}

	expected := `{"errors":[{"message":"method not allowed"}]}`
	if w.Body.String() != expected {
		t.Errorf("Body should match\n\tExpected: %s\n\tReceived: %s", expected, w.Body.String())
	}
}

type mockHealthChecker struct {
	err error
}

func (m *mockHealthChecker) Healthy(_ context.Context) error {
	return m.err
}

func TestHandleHealth_WithCheckers(t *testing.T) {
	tests := []struct {
		name         string
		checkers     []HealthChecker
		expectedBody string
		expectedCode int
	}{
		{
			name:         "all healthy",
			checkers:     []HealthChecker{&mockHealthChecker{}, &mockHealthChecker{}},
			expectedBody: `{"message": "Health OK"}`,
			expectedCode: http.StatusOK,
		},
		{
			name:         "one unhealthy",
			checkers:     []HealthChecker{&mockHealthChecker{}, &mockHealthChecker{err: errors.New("test-error")}},
			expectedBody: `{"message": "Health Unavailable"}`,
			expectedCode: http.StatusServiceUnavailable,
		},
		{
			name:         "no checkers",
			checkers:     nil,
			expectedBody: `{"message": "Health OK"}`,
			expectedCode: http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/health", nil)

			HandleHealth(tt.checkers...).ServeHTTP(w, req)

			if w.Code != tt.expectedCode {
				t.Errorf("Response code should match\n\tExpected: %d\n\tReceived: %d", tt.expectedCode, w.Code)
			}
			if w.Body.String() != tt.expectedBody {
				t.Errorf("Body should match\n\tExpected: %s\n\tReceived: %s", tt.expectedBody, w.Body.String())
			}
		})
	}
}

func TestServeHealthCheckMetrics(t *testing.T) {
	go ServeHealthCheckMetrics(t.Context())

	// The server listens in a goroutine, so wait for it to accept connections.
	var resp *http.Response
	var err error
	for range 100 {
		if resp, err = http.Get("http://localhost:9999/health"); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("Should not fail to make health request: %s", err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/health returned status code: %d expected: %d", resp.StatusCode, http.StatusOK)
	}
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), "Health OK") {
		t.Errorf("/health body did not contain Health OK: %s", string(b))
	}
	resp.Body.Close()

	resp, err = http.Get("http://localhost:9999/metrics")
	if err != nil {
		t.Fatalf("Should not fail to make metrics request: %s", err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/metrics returned status code: %d expected: %d", resp.StatusCode, http.StatusOK)
	}
	resp.Body.Close()
}

func TestHandleWithMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte("."))
	})
	tests := []struct {
		name       string
		middleware []func(http.Handler) http.Handler
		wantBody   string
	}{
		{
			name:       "without middleware",
			middleware: []func(http.Handler) http.Handler{},
			wantBody:   ".",
		},
		{
			name: "with middleware",
			middleware: []func(http.Handler) http.Handler{
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						_, _ = w.Write([]byte("man in the middle"))
						next.ServeHTTP(w, r)
					})
				},
			},
			wantBody: "man in the middle.",
		},
		{
			name: "with many middlewares",
			middleware: []func(http.Handler) http.Handler{
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						_, _ = w.Write([]byte("I'm looking at the "))
						next.ServeHTTP(w, r)
					})
				},
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						_, _ = w.Write([]byte("man in the middle"))
						next.ServeHTTP(w, r)
					})
				},
			},
			wantBody: "I'm looking at the man in the middle.",
		},
	}
	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "http://www.example.com/", nil)

			wrappedHandler := HandleWithMiddleware(handler, tt.middleware...)

			wrappedHandler.ServeHTTP(w, req)

			body, _ := io.ReadAll(w.Body)
			if string(body) != tt.wantBody {
				t.Errorf("Response body should match\n\tExpected: %s\n\tReceived: %s", tt.wantBody, string(body))
			}
		})
	}
}

func TestHandlePprof(t *testing.T) {
	tests := []struct {
		name            string
		path            string
		wantCode        int
		wantContentType string
	}{
		{name: "index", path: "/debug/pprof/", wantCode: http.StatusOK, wantContentType: "text/html; charset=utf-8"},
		{name: "named profile", path: "/debug/pprof/heap", wantCode: http.StatusOK, wantContentType: "application/octet-stream"},
		{name: "named profile as text", path: "/debug/pprof/goroutine?debug=1", wantCode: http.StatusOK, wantContentType: "text/plain; charset=utf-8"},
		{name: "cmdline", path: "/debug/pprof/cmdline", wantCode: http.StatusOK, wantContentType: "text/plain; charset=utf-8"},
		{name: "symbol", path: "/debug/pprof/symbol", wantCode: http.StatusOK, wantContentType: "text/plain; charset=utf-8"},
		{name: "cpu profile", path: "/debug/pprof/profile?seconds=1", wantCode: http.StatusOK, wantContentType: "application/octet-stream"},
		{name: "trace", path: "/debug/pprof/trace?seconds=1", wantCode: http.StatusOK, wantContentType: "application/octet-stream"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.Handle("/debug/pprof/", HandlePprof())

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			mux.ServeHTTP(w, req)

			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			if got := w.Header().Get("Content-Type"); got != tt.wantContentType {
				t.Errorf("content type = %q, want %q", got, tt.wantContentType)
			}
		})
	}
}

func TestHandleMetrics(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	HandleMetrics().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("code = %d, want %d", w.Code, http.StatusOK)
	}
}
