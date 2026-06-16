package pprof

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewServer(t *testing.T) {
	cfg := NewConfig(
		WithHost("localhost"),
		WithPort(8080),
		WithReadHeaderTimeout(5*time.Second),
	)

	server, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}

	if server.Address() != "localhost:8080" {
		t.Fatalf("expected address localhost:8080, got %q", server.Address())
	}
	if server.readHeaderTimeout != 5*time.Second {
		t.Fatalf("expected ReadHeaderTimeout 5s, got %v", server.readHeaderTimeout)
	}
}

func TestNewServerDefaults(t *testing.T) {
	server, err := NewServer(NewConfig())
	if err != nil {
		t.Fatal(err)
	}

	if server.Address() != "127.0.0.1:6060" {
		t.Fatalf("unexpected default address %q", server.Address())
	}
	if server.readHeaderTimeout != defaultReadHeaderTimeout {
		t.Fatalf("unexpected default timeout %v", server.readHeaderTimeout)
	}
}

func TestConfigValidate(t *testing.T) {
	_, err := NewServer(NewConfig(WithPort(-1)))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !errors.Is(err, ErrInvalidPort) {
		t.Fatalf("expected ErrInvalidPort, got %v", err)
	}
}

func TestRegisterFastEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)

	endpoints := []string{
		pprofURL,
		cmdlineURL,
		symbolURL,
		goroutineURL,
		heapURL,
		allocsURL,
		threadcreateURL,
		blockURL,
		mutexURL,
	}

	for _, endpoint := range endpoints {
		t.Run(endpoint, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, endpoint, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200 for %s, got %d", endpoint, rec.Code)
			}
		})
	}
}

func TestRegisterProfileEndpoint(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)

	req := httptest.NewRequest(http.MethodGet, profileURL+"?seconds=1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 for profile, got %d", rec.Code)
	}
}

func TestRunAndShutdown(t *testing.T) {
	server, err := NewServer(NewConfig(WithHost("127.0.0.1"), WithPort(16060)))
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
		resp, err := http.Get("http://" + server.Address() + pprofURL)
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
			t.Fatalf("expected graceful shutdown, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop in time")
	}
}
