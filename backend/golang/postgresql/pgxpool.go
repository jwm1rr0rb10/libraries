package psql

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"net"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxConnections = 50
	defaultMinConnections = 10
	defaultMaxRetryDelay  = 30 * time.Second
	defaultConnLifetime   = time.Hour
	baseRetryDelay        = 100 * time.Millisecond
	jitterFactor          = 0.2
)

// HealthChecker defines an interface for dependency health reporting.
// Implementations must be safe for concurrent use from multiple goroutines.
type HealthChecker interface {
	// SetStatus updates component status with optional details.
	SetStatus(dependencyName string, status bool, details interface{})
}

// Config holds PostgreSQL client configuration.
type Config struct {
	pgxConfig   *pgxpool.Config
	dsn         string
	maxAttempts int
	maxDelay    time.Duration
	health      struct {
		checker       HealthChecker
		intervalCheck time.Duration
		name          string
	}
	poolSettings struct {
		maxConns        int32
		minConns        int32
		maxConnLifetime time.Duration
	}
}

// Option configures the PostgreSQL client.
type Option func(*Config)

// WithMaxAttempts sets the maximum number of retry attempts for database operations.
func WithMaxAttempts(attempts int) Option {
	return func(cfg *Config) {
		cfg.maxAttempts = attempts
	}
}

// WithMaxDelay sets the maximum delay between retry attempts.
func WithMaxDelay(delay time.Duration) Option {
	return func(cfg *Config) {
		cfg.maxDelay = delay
	}
}

// WithBinaryExecMode enables binary query execution mode for better performance.
func WithBinaryExecMode(binary bool) Option {
	return func(cfg *Config) {
		if binary {
			cfg.pgxConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe
		}
	}
}

// WithHealthChecker configures health monitoring for the database connection.
func WithHealthChecker(name string, hc HealthChecker) Option {
	return func(cfg *Config) {
		cfg.health.checker = hc
		cfg.health.name = name
	}
}

// WithIntervalCheck sets the health check interval for background monitoring.
func WithIntervalCheck(interval time.Duration) Option {
	return func(cfg *Config) {
		cfg.health.intervalCheck = interval
	}
}

// WithConnectionPool configures connection pool parameters.
func WithConnectionPool(maxConns, minConns int32, maxLifetime time.Duration) Option {
	return func(cfg *Config) {
		cfg.poolSettings.maxConns = maxConns
		cfg.poolSettings.minConns = minConns
		cfg.poolSettings.maxConnLifetime = maxLifetime
	}
}

// NewConfig parses DSN and applies options.
func NewConfig(dsn string, options ...Option) (*Config, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("config parse error: %w", err)
	}

	config := &Config{
		pgxConfig:   cfg,
		dsn:         dsn,
		maxAttempts: 5,
		maxDelay:    defaultMaxRetryDelay,
	}

	// Set highload-optimized defaults
	config.poolSettings.maxConns = defaultMaxConnections
	config.poolSettings.minConns = defaultMinConnections
	config.poolSettings.maxConnLifetime = defaultConnLifetime

	for _, o := range options {
		o(config)
	}

	// Apply pool settings to pgx config
	config.pgxConfig.MaxConns = config.poolSettings.maxConns
	config.pgxConfig.MinConns = config.poolSettings.minConns
	config.pgxConfig.MaxConnLifetime = config.poolSettings.maxConnLifetime

	return config, nil
}

// Client represents a thread-safe PostgreSQL connection pool.
type Client struct {
	*pgxpool.Pool
	healthChecker HealthChecker
	cancelHealth  context.CancelFunc // For graceful shutdown of health checks
}

// NewClient creates a new PostgreSQL connection pool with highload optimizations,
// retry logic and health monitoring.
func NewClient(ctx context.Context, cfg *Config) (*Client, error) {
	// Create isolated random generator for retries
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	pool, err := pgxpool.NewWithConfig(ctx, cfg.pgxConfig)
	if err != nil {
		return nil, fmt.Errorf("connection pool creation failed: %w", err)
	}

	// Ping with retries
	pingErr := DoWithAttempts(ctx, r, func() error {
		return pool.Ping(ctx)
	}, cfg.maxAttempts, cfg.maxDelay)
	if pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("connection failed: %w", pingErr)
	}

	// Create context for health check shutdown
	healthCtx, cancel := context.WithCancel(context.Background())

	client := &Client{
		Pool:          pool,
		healthChecker: cfg.health.checker,
		cancelHealth:  cancel,
	}

	// Initialize generic HealthChecker if configured
	if cfg.health.checker != nil {
		if err := client.startHealthChecks(healthCtx, cfg); err != nil {
			cancel()
			pool.Close()
			return nil, fmt.Errorf("healthcheck init failed: %w", err)
		}
	}

	// Always start metrics-based availability check (fixes dead code bug)
	if err := checkPostgresAvailability(healthCtx, pool, cfg); err != nil {
		cancel()
		pool.Close()
		return nil, fmt.Errorf("metrics availability check init failed: %w", err)
	}

	return client, nil
}

// startHealthChecks initiates background health monitoring.
func (c *Client) startHealthChecks(ctx context.Context, cfg *Config) error {
	if cfg.health.intervalCheck == 0 {
		return fmt.Errorf("health check interval not configured")
	}

	go func() {
		ticker := time.NewTicker(cfg.health.intervalCheck)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				c.healthChecker.SetStatus(cfg.health.name, false, "health checks stopped")
				return
			case <-ticker.C:
				err := c.Ping(ctx)
				status := err == nil
				details := "connection healthy"
				if !status {
					details = fmt.Sprintf("connection error: %v", err)
				}
				c.healthChecker.SetStatus(cfg.health.name, status, details)
			}
		}
	}()

	return nil
}

// DoWithAttempts implements advanced retry logic with exponential backoff and jitter.
// Returns the last error wrapped so the root cause is not lost.
func DoWithAttempts(
	ctx context.Context,
	r *rand.Rand, // Isolated random generator
	fn func() error,
	maxAttempts int,
	maxDelay time.Duration,
) error {
	var lastErr error
	for i := 0; i < maxAttempts; i++ {
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		// Calculate exponential backoff with jitter
		backoff := time.Duration(math.Pow(2, float64(i))) * baseRetryDelay
		backoff = addJitter(backoff, r, jitterFactor)
		if backoff > maxDelay {
			backoff = maxDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
	}
	return fmt.Errorf("operation failed after %d attempts: %w", maxAttempts, lastErr)
}

// addJitter applies random jitter to duration to avoid thundering herd.
func addJitter(d time.Duration, r *rand.Rand, factor float64) time.Duration {
	jitter := factor * (r.Float64() - 0.5) // ±factor/2
	return time.Duration(float64(d) * (1 + jitter))
}

// DSNConfig contains parameters for building PostgreSQL connection string.
type DSNConfig struct {
	Username string
	Password string
	Host     string
	Port     string
	Database string
}

// ToPostgresDSN converts DSNConfig to a properly escaped PostgreSQL connection string.
func (c *DSNConfig) ToPostgresDSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(url.QueryEscape(c.Username), url.QueryEscape(c.Password)),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   "/" + c.Database,
	}
	return u.String()
}

// Close gracefully terminates the connection pool and health checks.
func (c *Client) Close() {
	if c == nil {
		return
	}

	// Stop health check goroutine first
	if c.cancelHealth != nil {
		c.cancelHealth()
	}

	// Close connection pool
	if c.Pool != nil {
		c.Pool.Close()
	}
}
