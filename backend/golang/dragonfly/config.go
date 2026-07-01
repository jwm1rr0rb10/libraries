package dragonfly

import (
	"time"

	"github.com/sony/gobreaker"
)

const (
	defaultDialTimeout            = 5 * time.Second
	defaultReadTimeout            = 3 * time.Second
	defaultWriteTimeout           = 3 * time.Second
	defaultPoolSize               = 20
	defaultMinIdleConns           = 5
	defaultConnectRetryMaxElapsed = 5 * time.Second
	defaultHealthCheckInterval    = 15 * time.Second
	defaultName                   = "dragonfly"
)

// HealthChecker is the interface for external health-check systems (e.g. Kubernetes readiness probes).
type HealthChecker interface {
	SetStatus(name string, status bool)
}

// Config holds all DragonflyDB connection parameters.
// Use NewDragonflyConfig + functional options (With*) for safe construction.
// This client is fully compatible with DragonflyDB and Redis.
type Config struct {
	address  string
	password string
	db       int
	isTLS    bool

	dialTimeout            time.Duration
	readTimeout            time.Duration
	writeTimeout           time.Duration
	poolSize               int
	minIdleConns           int
	connectRetryMaxElapsed time.Duration
	healthCheckInterval    time.Duration

	breakerConfig gobreaker.Settings

	health struct {
		checker HealthChecker
		name    string
	}

	enableCommandLogging bool // off by default – prevents log spam in production
}

// NewDragonflyConfig creates a validated Config instance for DragonflyDB.
// It is recommended to use this constructor + functional options.
func NewDragonflyConfig(
	address string,
	password string,
	db int,
	isTLS bool,
	opts ...Options,
) *Config {
	cfg := &Config{
		address:                address,
		password:               password,
		db:                     db,
		isTLS:                  isTLS,
		dialTimeout:            defaultDialTimeout,
		readTimeout:            defaultReadTimeout,
		writeTimeout:           defaultWriteTimeout,
		poolSize:               defaultPoolSize,
		minIdleConns:           defaultMinIdleConns,
		connectRetryMaxElapsed: defaultConnectRetryMaxElapsed,
		healthCheckInterval:    defaultHealthCheckInterval,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	cfg.applyDefaults()
	return cfg
}

// applyDefaults normalizes invalid configuration values.
func (c *Config) applyDefaults() {
	if c.db < 0 {
		c.db = 0
	}
	if c.poolSize < 1 {
		c.poolSize = defaultPoolSize
	}
	if c.connectRetryMaxElapsed <= 0 {
		c.connectRetryMaxElapsed = defaultConnectRetryMaxElapsed
	}
	if c.healthCheckInterval <= 0 {
		c.healthCheckInterval = defaultHealthCheckInterval
	}
}

// Validate checks whether the configuration can be used to create a client.
func (c *Config) Validate() error {
	if c == nil {
		return ErrNilConfig
	}
	if c.address == "" {
		return ErrEmptyAddress
	}
	return nil
}

// Address returns the configured DragonflyDB address.
func (c *Config) Address() string {
	if c == nil {
		return ""
	}
	return c.address
}

// GetHealthCheckInterval returns the health-check interval (with safe default).
func (c *Config) GetHealthCheckInterval() time.Duration {
	if c == nil || c.healthCheckInterval <= 0 {
		return defaultHealthCheckInterval
	}
	return c.healthCheckInterval
}
