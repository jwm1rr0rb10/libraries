package nats

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	defaultIntervalCheck = 10 * time.Second
	defaultName          = "nats"
)

// HealthChecker is an interface for integrating with external health-check systems
// (e.g. Kubernetes readiness/liveness probes, custom monitoring dashboards).
type HealthChecker interface {
	SetStatus(dependencyName string, status bool)
}

// SubscribeHandler is the signature for message handlers used by both Sync and Async subscribers.
type SubscribeHandler func(ctx context.Context, msg *nats.Msg) error

type Config struct {
	servers    []string
	consumerID string
	token      string
	username   string
	password   string
	debug      bool
	tracing    bool
	health     struct {
		checker       HealthChecker
		intervalCheck time.Duration
		name          string
	}
}

type OptionSetter func(*Config)

// WithToken sets NATS token authentication.
func WithToken(token string) OptionSetter {
	return func(c *Config) { c.token = token }
}

// WithCredentials sets username/password authentication.
func WithCredentials(username, password string) OptionSetter {
	return func(c *Config) {
		c.username = username
		c.password = password
	}
}

// WithDebug enables detailed debug logging and connection callbacks.
func WithDebug(debug bool) OptionSetter {
	return func(c *Config) { c.debug = debug }
}

// WithTracing enables OpenTelemetry tracing for publish/subscribe operations.
func WithTracing(tracing bool) OptionSetter {
	return func(c *Config) { c.tracing = tracing }
}

// WithHealthChecker registers an external health checker that will be notified
// about NATS availability changes.
func WithHealthChecker(name string, hc HealthChecker) OptionSetter {
	return func(cfg *Config) {
		cfg.health.checker = hc
		cfg.health.name = name
	}
}

// WithIntervalCheck sets how often the background health check goroutine runs.
func WithIntervalCheck(interval time.Duration) OptionSetter {
	return func(cfg *Config) {
		cfg.health.intervalCheck = interval
	}
}

// NewConfig creates a new NATS client configuration with optional functional options.
func NewConfig(servers []string, consumerID string, options ...OptionSetter) *Config {
	config := &Config{
		servers:    servers,
		consumerID: consumerID,
	}

	for _, option := range options {
		option(config)
	}

	config.applyDefaults()
	return config
}

func (c *Config) applyDefaults() {
	if c == nil {
		return
	}
	if c.health.checker != nil && c.health.name == "" {
		c.health.name = defaultName
	}
	if c.health.intervalCheck <= 0 {
		c.health.intervalCheck = defaultIntervalCheck
	}
}

// Validate checks whether the configuration can be used to create a client.
func (c *Config) Validate() error {
	if c == nil {
		return ErrNilConfig
	}
	if len(c.servers) == 0 {
		return ErrEmptyServers
	}
	return nil
}

// Servers returns configured NATS server URLs.
func (c *Config) Servers() []string {
	if c == nil {
		return nil
	}
	return c.servers
}

// ConsumerID returns the default consumer ID.
func (c *Config) ConsumerID() string {
	if c == nil {
		return ""
	}
	return c.consumerID
}

// HealthCheckInterval returns the configured background health-check interval.
func (c *Config) HealthCheckInterval() time.Duration {
	if c == nil || c.health.intervalCheck <= 0 {
		return defaultIntervalCheck
	}
	return c.health.intervalCheck
}
