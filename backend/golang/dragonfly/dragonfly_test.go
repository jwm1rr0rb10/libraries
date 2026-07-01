package dragonfly

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

type mockHealthChecker struct {
	name   string
	status bool
	calls  int
}

func (m *mockHealthChecker) SetStatus(name string, status bool) {
	m.name = name
	m.status = status
	m.calls++
}

func TestNewClientValidation(t *testing.T) {
	_, err := NewClient(context.Background(), nil)
	if !errors.Is(err, ErrNilConfig) {
		t.Fatalf("expected ErrNilConfig, got %v", err)
	}

	_, err = NewClient(context.Background(), NewConfig("", "", 0, false))
	if !errors.Is(err, ErrEmptyAddress) {
		t.Fatalf("expected ErrEmptyAddress, got %v", err)
	}
}

func TestNewClientConnectAndClose(t *testing.T) {
	mr := miniredis.RunT(t)

	cfg := NewConfig(
		mr.Addr(),
		"",
		0,
		false,
		WithHealthCheckInterval(20*time.Millisecond),
		WithConnectRetryMaxElapsed(2*time.Second),
	)

	client, err := NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if got, err := client.Ping(context.Background()).Result(); err != nil || got != "PONG" {
		t.Fatalf("ping = %q, err = %v", got, err)
	}

	if client.CircuitBreaker() == nil {
		t.Fatal("expected non-nil circuit breaker")
	}
}

func TestNewClientUsesIndependentHealthContext(t *testing.T) {
	mr := miniredis.RunT(t)

	checker := &mockHealthChecker{}
	cfg := NewConfig(
		mr.Addr(),
		"",
		0,
		false,
		WithHealthChecker("cache", checker),
		WithHealthCheckInterval(20*time.Millisecond),
	)

	connectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	client, err := NewClient(connectCtx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	cancel()

	time.Sleep(60 * time.Millisecond)
	if checker.calls == 0 {
		t.Fatal("expected health checker updates after connect context is canceled")
	}
	if !checker.status {
		t.Fatal("expected healthy status after successful connect")
	}
}

func TestNewClientWithHealthChecker(t *testing.T) {
	mr := miniredis.RunT(t)

	checker := &mockHealthChecker{}
	cfg := NewConfig(
		mr.Addr(),
		"",
		0,
		false,
		WithHealthChecker("cache", checker),
		WithHealthCheckInterval(20*time.Millisecond),
	)

	client, err := NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	time.Sleep(60 * time.Millisecond)
	if checker.name != "cache" {
		t.Fatalf("checker name = %q, want cache", checker.name)
	}
	if !checker.status {
		t.Fatal("expected healthy status")
	}
}

func TestNewClientConnectionFailure(t *testing.T) {
	cfg := NewConfig(
		"127.0.0.1:1",
		"",
		0,
		false,
		WithConnectRetryMaxElapsed(200*time.Millisecond),
	)

	_, err := NewClient(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected connection error")
	}
}

func TestCheckConnection(t *testing.T) {
	mr := miniredis.RunT(t)

	cfg := NewConfig(mr.Addr(), "", 0, false)
	client, err := NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	ok, latency := checkConnection(context.Background(), client)
	if !ok {
		t.Fatal("expected successful ping")
	}
	if latency < 0 {
		t.Fatalf("unexpected latency: %v", latency)
	}
}

func TestCloseMarksUnavailable(t *testing.T) {
	mr := miniredis.RunT(t)

	checker := &mockHealthChecker{}
	cfg := NewConfig(
		mr.Addr(),
		"",
		0,
		false,
		WithHealthChecker("cache", checker),
	)

	client, err := NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if checker.status {
		t.Fatal("expected unhealthy status after close")
	}
}

func TestLogErrorThrottling(t *testing.T) {
	logError("127.0.0.1:6379", 1)
	logError("127.0.0.1:6379", 2)
	logError("127.0.0.1:6379", 5)
	logError("127.0.0.1:6379", 10)
}
