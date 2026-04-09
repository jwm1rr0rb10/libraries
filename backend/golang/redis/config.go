package redis

import (
	"log/slog"
	"time"

	"github.com/sony/gobreaker"
)

const (
	defaultDialTimeout         = 5 * time.Second
	defaultReadTimeout         = 3 * time.Second
	defaultWriteTimeout        = 3 * time.Second
	defaultPoolSize            = 20
	defaultMinIdleConns        = 5
	defaultMaxRetries          = 5
	defaultHealthCheckInterval = 15 * time.Second
	defaultName                = "redis"
)

// HealthChecker is the interface for external health-check systems (e.g. Kubernetes readiness probes).
type HealthChecker interface {
	SetStatus(name string, status bool)
}

// Config holds all Redis connection parameters.
// Use NewRedisConfig + functional options (With*) for safe construction.
type Config struct {
	address  string
	password string
	db       int
	isTLS    bool

	dialTimeout         time.Duration
	readTimeout         time.Duration
	writeTimeout        time.Duration
	poolSize            int
	minIdleConns        int
	maxRetries          int
	healthCheckInterval time.Duration

	breakerConfig gobreaker.Settings

	health struct {
		checker HealthChecker
		name    string
	}

	enableCommandLogging bool // off by default – prevents log spam in production
}

// NewRedisConfig creates a validated Config instance.
func NewRedisConfig(
	address string,
	password string,
	db int,
	isTLS bool,
	opts ...Options,
) *Config {
	cfg := &Config{
		address:             address,
		password:            password,
		db:                  db,
		isTLS:               isTLS,
		dialTimeout:         defaultDialTimeout,
		readTimeout:         defaultReadTimeout,
		writeTimeout:        defaultWriteTimeout,
		poolSize:            defaultPoolSize,
		minIdleConns:        defaultMinIdleConns,
		maxRetries:          defaultMaxRetries,
		healthCheckInterval: defaultHealthCheckInterval,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	cfg.validate()
	return cfg
}

// validate performs basic sanity checks on the configuration.
func (c *Config) validate() {
	if c.address == "" {
		slog.Warn("Redis: empty address provided – this will fail to connect")
	}
	if c.db < 0 {
		slog.Warn("Redis: DB number must be >= 0, resetting to 0", "db", c.db)
		c.db = 0
	}
	if c.poolSize < 1 {
		c.poolSize = defaultPoolSize
	}
	if c.healthCheckInterval <= 0 {
		c.healthCheckInterval = defaultHealthCheckInterval
	}
}

// GetHealthCheckInterval returns the health-check interval (with safe default).
func (c *Config) GetHealthCheckInterval() time.Duration {
	if c.healthCheckInterval <= 0 {
		return defaultHealthCheckInterval
	}
	return c.healthCheckInterval
}
