package redis

import (
	"errors"
	"testing"
	"time"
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
			cfg:     NewRedisConfig("", "secret", 0, false),
			wantErr: ErrEmptyAddress,
		},
		{
			name: "valid config",
			cfg:  NewRedisConfig("127.0.0.1:6379", "", 0, false),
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
	cfg := NewRedisConfig("127.0.0.1:6379", "pw", -1, false,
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
	if cfg.connectRetryMaxElapsed != 2*time.Second {
		t.Fatalf("connectRetryMaxElapsed = %v, want 2s", cfg.connectRetryMaxElapsed)
	}
	if cfg.GetHealthCheckInterval() != defaultHealthCheckInterval {
		t.Fatalf("health interval = %v, want default", cfg.GetHealthCheckInterval())
	}
	if cfg.Address() != "127.0.0.1:6379" {
		t.Fatalf("address = %q", cfg.Address())
	}
}
