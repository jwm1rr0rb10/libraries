package dragonfly

import (
	"crypto/tls"
	"time"

	"github.com/sony/gobreaker"
)

// Options is a functional option for Config.
type Options func(*Config)

// WithTimeoutConfig sets connection timeouts.
func WithTimeoutConfig(dial, read, write time.Duration) Options {
	return func(cfg *Config) {
		if dial > 0 {
			cfg.dialTimeout = dial
		}
		if read > 0 {
			cfg.readTimeout = read
		}
		if write > 0 {
			cfg.writeTimeout = write
		}
	}
}

// WithPoolConfig configures the connection pool.
// DragonflyDB is multi-threaded and benefits from larger pools than single-threaded Redis.
func WithPoolConfig(size, minIdle int) Options {
	return func(cfg *Config) {
		if size > 0 {
			cfg.poolSize = size
		}
		if minIdle >= 0 {
			cfg.minIdleConns = minIdle
		}
	}
}

// WithProtocol sets the RESP protocol version (2 or 3). Default is RESP3.
func WithProtocol(version int) Options {
	return func(cfg *Config) {
		cfg.protocol = version
	}
}

// WithTLSConfig sets a custom TLS configuration for DragonflyDB connections.
// When set, it takes precedence over the boolean isTLS flag from NewConfig.
func WithTLSConfig(tlsConfig *tls.Config) Options {
	return func(cfg *Config) {
		cfg.tlsConfig = tlsConfig
	}
}

// WithCircuitBreaker configures the circuit breaker applied to all commands.
func WithCircuitBreaker(settings gobreaker.Settings) Options {
	return func(cfg *Config) {
		cfg.breakerConfig = settings
	}
}

// WithHealthCheckInterval configures health check frequency.
func WithHealthCheckInterval(interval time.Duration) Options {
	return func(cfg *Config) {
		if interval > 0 {
			cfg.healthCheckInterval = interval
		}
	}
}

// WithHealthChecker registers an external health checker.
func WithHealthChecker(name string, hc HealthChecker) Options {
	return func(cfg *Config) {
		cfg.health.checker = hc
		cfg.health.name = name
	}
}

// WithEnableCommandLogging enables per-command debug logging.
// Avoid in high-throughput production paths.
func WithEnableCommandLogging(enabled bool) Options {
	return func(cfg *Config) {
		cfg.enableCommandLogging = enabled
	}
}

// WithConnectRetryMaxElapsed sets the maximum time spent retrying the initial connection.
func WithConnectRetryMaxElapsed(timeout time.Duration) Options {
	return func(cfg *Config) {
		if timeout > 0 {
			cfg.connectRetryMaxElapsed = timeout
		}
	}
}
