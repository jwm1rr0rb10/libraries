package dragonfly

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/cenkalti/backoff/v5"
	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
)

// Client wraps *redis.Client with production-grade features:
//   - Circuit breaker (initial connection + manual use)
//   - Background health checks + Prometheus metrics
//   - Optional structured command logging
//
// DragonflyDB is a high-performance, Redis-compatible in-memory database.
// This client works seamlessly with DragonflyDB (and Redis) thanks to full protocol compatibility.
// DragonflyDB often provides significantly higher throughput on multi-core systems
// compared to traditional Redis, making it excellent for high-frequency trading,
// market data ingestion, order books, and other high-concurrency workloads.
type Client struct {
	*redis.Client
	breaker      *gobreaker.CircuitBreaker
	cmdLogger    redis.Hook
	healthCancel context.CancelFunc
}

// NewClient creates a robust, production-ready DragonflyDB client.
// All public methods from go-redis/v9 are available via embedding.
//
// DragonflyDB is fully compatible with the Redis protocol, so this client works out of the box.
// For maximum performance on modern hardware (many cores), DragonflyDB is often superior
// to Redis for high-throughput scenarios like HFT, real-time analytics, and caching.
func NewClient(ctx context.Context, cfg *Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}

	options := &redis.Options{
		Addr:         cfg.address,
		Password:     cfg.password,
		DB:           cfg.db,
		DialTimeout:  cfg.dialTimeout,
		ReadTimeout:  cfg.readTimeout,
		WriteTimeout: cfg.writeTimeout,
		PoolSize:     cfg.poolSize,
		MinIdleConns: cfg.minIdleConns,
	}

	if cfg.isTLS {
		options.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	baseClient := redis.NewClient(options)
	cl := &Client{
		Client: baseClient,
	}

	// Optional structured command logging (only if explicitly enabled)
	if cfg.enableCommandLogging {
		cl.cmdLogger = createCommandLoggerHook()
		baseClient.AddHook(cl.cmdLogger)
	}

	// Circuit breaker with sensible defaults
	if cfg.breakerConfig.Name == "" {
		cfg.breakerConfig.Name = fmt.Sprintf("%s-%s", defaultName, cfg.address)
	}
	cl.breaker = gobreaker.NewCircuitBreaker(cfg.breakerConfig)

	// Initial connection with exponential backoff + circuit breaker
	if err := cl.connectWithRetry(ctx, cfg); err != nil {
		_ = cl.Close()
		return nil, fmt.Errorf("failed to connect to DragonflyDB %s: %w", cfg.address, err)
	}

	slog.Info("DragonflyDB client connected successfully",
		"address", cfg.address,
		"db", cfg.db,
		"pool_size", cfg.poolSize)

	markConnected(cfg)

	healthCtx, healthCancel := context.WithCancel(context.Background())
	cl.healthCancel = healthCancel
	go startHealthCheck(healthCtx, cl, cfg)

	return cl, nil
}

// connectWithRetry performs the initial Ping with retry logic (backoff/v5 compatible).
func (c *Client) connectWithRetry(ctx context.Context, cfg *Config) error {
	b := backoff.NewExponentialBackOff()

	operation := func() (any, error) {
		_, err := c.breaker.Execute(func() (interface{}, error) {
			return nil, c.Ping(ctx).Err()
		})
		return nil, err
	}

	_, err := backoff.Retry(ctx, operation,
		backoff.WithBackOff(b),
		backoff.WithMaxElapsedTime(cfg.connectRetryMaxElapsed),
	)
	return err
}

// Close gracefully shuts down the client and stops background health checks.
func (c *Client) Close() error {
	if c.healthCancel != nil {
		c.healthCancel()
		c.healthCancel = nil
	}
	if c.breaker != nil {
		c.breaker = nil
	}
	if c.Client == nil {
		return nil
	}
	return c.Client.Close()
}

// createCommandLoggerHook returns a hook that logs at DEBUG (success) or WARN (error).
func createCommandLoggerHook() redis.Hook {
	return &loggingHook{}
}

type loggingHook struct{}

func (h *loggingHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		slog.Debug("DragonflyDB dial", "network", network, "addr", addr)
		return next(ctx, network, addr)
	}
}

func (h *loggingHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		dur := time.Since(start)

		if err != nil {
			slog.Warn("DragonflyDB command failed",
				"cmd", cmd.Name(),
				"duration", dur,
				"error", err)
		} else {
			slog.Debug("DragonflyDB command",
				"cmd", cmd.Name(),
				"duration", dur)
		}
		return err
	}
}

func (h *loggingHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmds)
		slog.Debug("DragonflyDB pipeline completed",
			"commands", len(cmds),
			"duration", time.Since(start),
			"error", err)
		return err
	}
}
