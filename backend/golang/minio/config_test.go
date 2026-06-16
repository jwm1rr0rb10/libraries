package minio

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
		{name: "nil config", cfg: nil, wantErr: ErrNilConfig},
		{name: "empty endpoint", cfg: NewConfig("", "key", "secret"), wantErr: ErrEmptyEndpoint},
		{name: "valid config", cfg: NewConfig("127.0.0.1:9000", "key", "secret")},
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
	checker := &mockHealthChecker{}
	cfg := NewConfig("127.0.0.1:9000", "key", "secret",
		WithHealthChecker("", checker),
		WithIntervalCheck(0),
	)

	if cfg.health.name != defaultName {
		t.Fatalf("health name = %q, want %q", cfg.health.name, defaultName)
	}
	if cfg.HealthCheckInterval() != defaultIntervalCheck {
		t.Fatalf("interval = %v, want default", cfg.HealthCheckInterval())
	}
	if cfg.Endpoint() != "127.0.0.1:9000" {
		t.Fatalf("endpoint = %q", cfg.Endpoint())
	}
}

func TestWithSecure(t *testing.T) {
	cfg := NewConfig("127.0.0.1:9000", "key", "secret", WithSecure(true))
	if !cfg.secure {
		t.Fatal("expected secure=true")
	}
}

func TestWithIntervalCheck(t *testing.T) {
	cfg := NewConfig("127.0.0.1:9000", "key", "secret", WithIntervalCheck(3*time.Second))
	if cfg.HealthCheckInterval() != 3*time.Second {
		t.Fatalf("interval = %v", cfg.HealthCheckInterval())
	}
}
