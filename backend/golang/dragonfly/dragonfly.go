package dragonfly

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"

	"github.com/cenkalti/backoff/v5"
	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
)

// Client is a production-ready DragonflyDB client.
//
// DragonflyDB is a multi-threaded, Redis-protocol-compatible in-memory datastore.
// go-redis/v9 is used as the wire protocol driver (officially supported by DragonflyDB),
// while this package adds Dragonfly-tuned pooling, circuit breaking, health checks,
// and Prometheus metrics on top.
//
// All standard datastore methods are available via embedding (Get, ZAdd, Pipeline, etc.).
type Client struct {
	*redis.Client
	breaker      *gobreaker.CircuitBreaker
	healthCancel context.CancelFunc
	cfg          *Config
}

// NewClient creates and connects a DragonflyDB client.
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
		Protocol:     cfg.protocol,
	}

	if cfg.tlsConfig != nil {
		options.TLSConfig = cfg.tlsConfig
	} else if cfg.isTLS {
		options.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	baseClient := redis.NewClient(options)
	cl := &Client{
		Client: baseClient,
		cfg:    cfg,
	}

	if cfg.breakerConfig.Name == "" {
		cfg.breakerConfig.Name = fmt.Sprintf("%s-%s", defaultName, cfg.address)
	}
	cl.breaker = gobreaker.NewCircuitBreaker(cfg.breakerConfig)
	baseClient.AddHook(&breakerHook{breaker: cl.breaker})

	if cfg.enableCommandLogging {
		baseClient.AddHook(&loggingHook{})
	}

	if err := cl.connectWithRetry(ctx); err != nil {
		_ = cl.Close()
		return nil, fmt.Errorf("failed to connect to DragonflyDB %s: %w", cfg.address, err)
	}

	slog.Info("DragonflyDB client connected",
		"address", cfg.address,
		"db", cfg.db,
		"pool_size", cfg.poolSize,
		"protocol", cfg.protocol)

	markConnected(cfg)

	healthCtx, healthCancel := context.WithCancel(context.Background())
	cl.healthCancel = healthCancel
	go startHealthCheck(healthCtx, cl, cfg)

	return cl, nil
}

// CircuitBreaker returns the client's circuit breaker for advanced/manual use.
func (c *Client) CircuitBreaker() *gobreaker.CircuitBreaker {
	if c == nil {
		return nil
	}
	return c.breaker
}

func (c *Client) connectWithRetry(ctx context.Context) error {
	b := backoff.NewExponentialBackOff()

	operation := func() (any, error) {
		_, err := c.breaker.Execute(func() (any, error) {
			return nil, c.Ping(ctx).Err()
		})
		return nil, err
	}

	_, err := backoff.Retry(ctx, operation,
		backoff.WithBackOff(b),
		backoff.WithMaxElapsedTime(c.cfg.connectRetryMaxElapsed),
	)
	return err
}

// Close stops health checks, marks the instance unavailable, and closes the connection pool.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}

	if c.healthCancel != nil {
		c.healthCancel()
		c.healthCancel = nil
	}

	if c.cfg != nil {
		markDisconnected(c.cfg)
		c.cfg = nil
	}

	c.breaker = nil

	if c.Client == nil {
		return nil
	}
	err := c.Client.Close()
	c.Client = nil
	return err
}
