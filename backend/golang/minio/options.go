package minio

import "time"

const (
	defaultIntervalCheck = 10 * time.Second
	defaultName          = "minio"
)

// HealthChecker is an interface for integrating with external health-check systems
// (e.g. Kubernetes readiness probes, custom monitoring services).
type HealthChecker interface {
	SetStatus(dependencyName string, status bool)
}

type Config struct {
	endpoint        string
	accessKeyID     string
	secretAccessKey string
	secure          bool // whether to use HTTPS
	health          struct {
		checker       HealthChecker
		intervalCheck time.Duration
		name          string
	}
}

type Options func(*Config)

// WithHealthChecker registers an external health checker that will be notified
// about MinIO availability changes.
func WithHealthChecker(name string, hc HealthChecker) Options {
	return func(cfg *Config) {
		cfg.health.checker = hc
		cfg.health.name = name
	}
}

// WithIntervalCheck sets how often the background health check goroutine runs.
func WithIntervalCheck(interval time.Duration) Options {
	return func(cfg *Config) {
		cfg.health.intervalCheck = interval
	}
}

// WithSecure enables HTTPS (TLS) for the MinIO client connection.
// Default is false to preserve backward compatibility with existing setups.
func WithSecure(secure bool) Options {
	return func(cfg *Config) {
		cfg.secure = secure
	}
}

// NewConfig creates a new MinIO client configuration with optional functional options.
func NewConfig(endpoint, accessKeyID, secretAccessKey string, options ...Options) *Config {
	config := &Config{
		endpoint:        endpoint,
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
	}

	for _, opt := range options {
		opt(config)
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
	if c.endpoint == "" {
		return ErrEmptyEndpoint
	}
	return nil
}

// Endpoint returns the configured MinIO endpoint.
func (c *Config) Endpoint() string {
	if c == nil {
		return ""
	}
	return c.endpoint
}

// HealthCheckInterval returns the configured background health-check interval.
func (c *Config) HealthCheckInterval() time.Duration {
	if c == nil || c.health.intervalCheck <= 0 {
		return defaultIntervalCheck
	}
	return c.health.intervalCheck
}
