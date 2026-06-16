package nats

import (
	"errors"
	"testing"
	"time"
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

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr error
	}{
		{name: "nil config", cfg: nil, wantErr: ErrNilConfig},
		{name: "empty servers", cfg: NewConfig(nil, "consumer"), wantErr: ErrEmptyServers},
		{name: "valid config", cfg: NewConfig([]string{"nats://127.0.0.1:4222"}, "consumer")},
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
	cfg := NewConfig([]string{"nats://127.0.0.1:4222"}, "worker",
		WithHealthChecker("", checker),
		WithIntervalCheck(0),
	)

	if cfg.health.name != defaultName {
		t.Fatalf("health name = %q, want %q", cfg.health.name, defaultName)
	}
	if cfg.HealthCheckInterval() != defaultIntervalCheck {
		t.Fatalf("interval = %v, want default", cfg.HealthCheckInterval())
	}
	if cfg.ConsumerID() != "worker" {
		t.Fatalf("consumer id = %q", cfg.ConsumerID())
	}
	if len(cfg.Servers()) != 1 {
		t.Fatalf("servers = %v", cfg.Servers())
	}
}

func TestWithIntervalCheck(t *testing.T) {
	cfg := NewConfig([]string{"nats://127.0.0.1:4222"}, "worker", WithIntervalCheck(3*time.Second))
	if cfg.HealthCheckInterval() != 3*time.Second {
		t.Fatalf("interval = %v", cfg.HealthCheckInterval())
	}
}
