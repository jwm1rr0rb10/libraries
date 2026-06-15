package metrics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewServer_InvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr error
	}{
		{
			name:    "nil config",
			cfg:     nil,
			wantErr: ErrNilConfig,
		},
		{
			name:    "empty host",
			cfg:     NewConfig(WithHost("")),
			wantErr: ErrEmptyHost,
		},
		{
			name:    "zero port",
			cfg:     NewConfig(WithPort(0)),
			wantErr: ErrZeroPort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewServer(tt.cfg)
			if err == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestConfigAddress(t *testing.T) {
	cfg := NewConfig(WithHost("127.0.0.1"), WithPort(9090))
	if cfg.Address() != "127.0.0.1:9090" {
		t.Fatalf("unexpected address %q", cfg.Address())
	}
}

func TestServerLifecycle(t *testing.T) {
	cfg := NewConfig(WithHost("127.0.0.1"), WithPort(18081))
	server, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)

	go func() {
		errCh <- server.Run(ctx)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + cfg.Address() + "/metrics")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("server stopped with error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop in time")
	}
}

func TestHTTPMiddlewareRecordsStatus(t *testing.T) {
	handler := RequestDurationMetricHTTPMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestHTTPMiddlewareRePanics(t *testing.T) {
	handler := RequestDurationMetricHTTPMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic to propagate")
		}
	}()

	handler.ServeHTTP(rec, req)
}

func TestGRPCMonitorDefaults(t *testing.T) {
	monitor := NewGRPCConnectionMonitor(nil, 0, "from", "to")
	if monitor.pingTimer != defaultPingTimer {
		t.Fatalf("expected default ping timer, got %v", monitor.pingTimer)
	}
}
