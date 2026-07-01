package dragonfly

import (
	"errors"
	"testing"
	"time"

	"github.com/sony/gobreaker"
)

func TestConfigValidate(t *testing.T) {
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
			name:    "empty address",
			cfg:     NewConfig("", "secret", 0, false),
			wantErr: ErrEmptyAddress,
		},
		{
			name: "valid config",
			cfg:  NewConfig("127.0.0.1:6379", "", 0, false),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := NewConfig("127.0.0.1:6379", "pw", -1, false,
		WithPoolConfig(0, 3),
		WithConnectRetryMaxElapsed(2*time.Second),
		WithHealthCheckInterval(0),
	)

	if cfg.db != 0 {
		t.Fatalf("db = %d, want 0", cfg.db)
	}
	if cfg.poolSize != defaultPoolSize {
		t.Fatalf("poolSize = %d, want %d", cfg.poolSize, defaultPoolSize)
	}
	if cfg.minIdleConns != 3 {
		t.Fatalf("minIdleConns = %d, want 3", cfg.minIdleConns)
	}
	if cfg.protocol != defaultProtocol {
		t.Fatalf("protocol = %d, want %d", cfg.protocol, defaultProtocol)
	}
	if cfg.connectRetryMaxElapsed != 2*time.Second {
		t.Fatalf("connectRetryMaxElapsed = %v, want 2s", cfg.connectRetryMaxElapsed)
	}
	if cfg.GetHealthCheckInterval() != defaultHealthCheckInterval {
		t.Fatalf("health interval = %v, want default", cfg.GetHealthCheckInterval())
	}
	if cfg.Address() != "127.0.0.1:6379" {
		t.Fatalf("address = %q", cfg.Address())
	}
	if cfg.breakerConfig.ReadyToTrip == nil {
		t.Fatal("expected default ReadyToTrip")
	}
	if cfg.breakerConfig.Timeout != defaultBreakerTimeout {
		t.Fatalf("breaker timeout = %v", cfg.breakerConfig.Timeout)
	}
}

func TestConfigClampsMinIdleToPoolSize(t *testing.T) {
	cfg := NewConfig("127.0.0.1:6379", "", 0, false, WithPoolConfig(10, 50))
	if cfg.minIdleConns != 10 {
		t.Fatalf("minIdleConns = %d, want 10", cfg.minIdleConns)
	}
}

func TestWithCircuitBreakerPreservesCustomSettings(t *testing.T) {
	trip := func(counts gobreaker.Counts) bool { return counts.TotalFailures > 1 }
	cfg := NewConfig("127.0.0.1:6379", "", 0, false, WithCircuitBreaker(gobreaker.Settings{
		ReadyToTrip: trip,
		Timeout:     7 * time.Second,
		Interval:    11 * time.Second,
		MaxRequests: 9,
	}))

	if cfg.breakerConfig.ReadyToTrip == nil {
		t.Fatal("expected custom ReadyToTrip")
	}
	if cfg.breakerConfig.Timeout != 7*time.Second {
		t.Fatalf("timeout = %v", cfg.breakerConfig.Timeout)
	}
	if cfg.breakerConfig.Interval != 11*time.Second {
		t.Fatalf("interval = %v", cfg.breakerConfig.Interval)
	}
	if cfg.breakerConfig.MaxRequests != 9 {
		t.Fatalf("maxRequests = %d", cfg.breakerConfig.MaxRequests)
	}
}
