package pprof

import (
	"fmt"
	"time"
)

const (
	defaultHost              = "127.0.0.1"
	defaultPort              = 6060
	defaultReadHeaderTimeout = 10 * time.Second
)

// Config holds the configuration for the pprof server.
type Config struct {
	Host              string
	Port              int
	ReadHeaderTimeout time.Duration
}

// Option configures the pprof server.
type Option func(*Config)

// NewConfig creates a Config with sensible defaults.
func NewConfig(opts ...Option) Config {
	cfg := Config{
		Host:              defaultHost,
		Port:              defaultPort,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
	}

	for _, opt := range opts {
		opt(&cfg)
	}

	return cfg
}

// WithHost sets the listen host.
func WithHost(host string) Option {
	return func(c *Config) { c.Host = host }
}

// WithPort sets the listen port.
func WithPort(port int) Option {
	return func(c *Config) { c.Port = port }
}

// WithReadHeaderTimeout sets the read header timeout.
func WithReadHeaderTimeout(timeout time.Duration) Option {
	return func(c *Config) { c.ReadHeaderTimeout = timeout }
}

// Validate checks the configuration.
func (c Config) Validate() error {
	if c.Port < 0 {
		return ErrInvalidPort
	}
	return nil
}

// Address returns host:port for the configured server.
func (c Config) Address() string {
	host := c.Host
	if host == "" {
		host = defaultHost
	}

	port := c.Port
	if port == 0 {
		port = defaultPort
	}

	return fmt.Sprintf("%s:%d", host, port)
}
