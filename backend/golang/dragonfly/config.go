package dragonfly

import (
	"crypto/tls"
	"time"

	"github.com/sony/gobreaker"
)

const (
	defaultDialTimeout            = 5 * time.Second
	defaultReadTimeout            = 3 * time.Second
	defaultWriteTimeout           = 3 * time.Second
	defaultPoolSize               = 100
	defaultMinIdleConns           = 20
	defaultConnectRetryMaxElapsed = 5 * time.Second
	defaultHealthCheckInterval    = 15 * time.Second
	defaultBreakerTimeout         = 30 * time.Second
	defaultBreakerInterval        = 60 * time.Second
	defaultBreakerMaxRequests     = 3
	defaultProtocol               = 3
	defaultName                   = "dragonfly"
)

// HealthChecker integrates with external probe systems (e.g. Kubernetes readiness).
type HealthChecker interface {
	SetStatus(name string, status bool)
}

// Config holds DragonflyDB connection parameters.
// Construct with NewConfig and functional options (With*).
type Config struct {
	address  string
	password string
	db       int
	isTLS    bool
	protocol int

	tlsConfig *tls.Config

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

	enableCommandLogging bool
}

// NewConfig creates a DragonflyDB client configuration with production defaults
// tuned for DragonflyDB's multi-threaded architecture (larger pool, RESP3).
func NewConfig(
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
		protocol:               defaultProtocol,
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

// NewDragonflyConfig is deprecated; use NewConfig instead.
func NewDragonflyConfig(
	address string,
	password string,
	db int,
	isTLS bool,
	opts ...Options,
) *Config {
	return NewConfig(address, password, db, isTLS, opts...)
}

func (c *Config) applyDefaults() {
	if c == nil {
		return
	}

	if c.db < 0 {
		c.db = 0
	}
	if c.poolSize < 1 {
		c.poolSize = defaultPoolSize
	}
	if c.minIdleConns < 0 {
		c.minIdleConns = 0
	}
	if c.minIdleConns > c.poolSize {
		c.minIdleConns = c.poolSize
	}
	if c.protocol != 2 && c.protocol != 3 {
		c.protocol = defaultProtocol
	}
	if c.connectRetryMaxElapsed <= 0 {
		c.connectRetryMaxElapsed = defaultConnectRetryMaxElapsed
	}
	if c.healthCheckInterval <= 0 {
		c.healthCheckInterval = defaultHealthCheckInterval
	}

	if c.breakerConfig.ReadyToTrip == nil {
		c.breakerConfig.ReadyToTrip = defaultReadyToTrip
	}
	if c.breakerConfig.Timeout == 0 {
		c.breakerConfig.Timeout = defaultBreakerTimeout
	}
	if c.breakerConfig.Interval == 0 {
		c.breakerConfig.Interval = defaultBreakerInterval
	}
	if c.breakerConfig.MaxRequests == 0 {
		c.breakerConfig.MaxRequests = defaultBreakerMaxRequests
	}
}

func defaultReadyToTrip(counts gobreaker.Counts) bool {
	return counts.ConsecutiveFailures > 5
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
