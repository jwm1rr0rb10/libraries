package dragonfly

import (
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

// WithPoolConfig configures connection pool settings.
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

// WithCircuitBreaker configures the circuit breaker.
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

// WithEnableCommandLogging enables detailed command logging (for debugging only!).
// WARNING: This has significant performance impact in high-throughput environments.
// Default = false (changed from the original noisy behaviour).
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
