# DragonflyDB Client – Production-Grade Go Library

**A robust, observable, and production-ready client for DragonflyDB.**

DragonflyDB is a multi-threaded, Redis-protocol-compatible in-memory datastore. This library uses [go-redis/v9](https://github.com/redis/go-redis) as the wire driver (officially supported by DragonflyDB) and adds Dragonfly-tuned pooling, circuit breaking on every command, health checks, Prometheus metrics, and structured logging.

Perfect for **high-frequency trading**, real-time market data, order books, caching, and high-concurrency workloads.

---

## Why DragonflyDB + This Client?

- **Multi-threaded architecture** — utilizes all CPU cores
- **Higher throughput & lower latency** on modern hardware
- **Lower memory usage** for the same workload
- **RESP3 by default** — modern protocol, better type handling
- **Large connection pool defaults** (100/20) — tuned for DragonflyDB concurrency

---

## Features

- **Circuit Breaker** on all commands (`sony/gobreaker`)
- **Background Health Checks** with Prometheus metrics
- **External Health Checker** for Kubernetes probes
- **Exponential Backoff** on initial connection
- **Structured Logging** (`log/slog`) — command logging off by default
- **TLS 1.2+** with optional custom `*tls.Config`
- **Public type aliases** — import only `dragonfly`, not `go-redis`
- **Clean error wrappers** with `dragonfly:` prefix

---

## Installation

```bash
go get github.com/jwm1rr0rb10/libraries/backend/golang/dragonfly
```

## Quick Start

```go
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/jwm1rr0rb10/libraries/backend/golang/dragonfly"
)

func main() {
	ctx := context.Background()

	cfg := dragonfly.NewConfig(
		"dragonfly:6379",
		"super-secret-password",
		0,
		false,
		dragonfly.WithTimeoutConfig(5*time.Second, 3*time.Second, 3*time.Second),
		dragonfly.WithPoolConfig(100, 20),
		dragonfly.WithHealthCheckInterval(10*time.Second),
	)

	client, err := dragonfly.NewClient(ctx, cfg)
	if err != nil {
		slog.Error("Failed to create DragonflyDB client", "error", err)
		os.Exit(1)
	}
	defer client.Close()

	pong, err := client.Ping(ctx).Result()
	if err != nil {
		slog.Error("DragonflyDB ping failed", "error", err)
		return
	}
	slog.Info("DragonflyDB connected", "pong", pong)

	// Order book example (HFT)
	client.ZAdd(ctx, "orderbook:BTCUSDT:bids", dragonfly.Z{Score: 65000.5, Member: "order-123"})
}
```

---

## Configuration

Use `NewConfig` + functional options. `NewDragonflyConfig` is kept as a deprecated alias.

| Option | Description | Default |
|:-------|:------------|:--------|
| `WithTimeoutConfig(dial, read, write)` | Connection timeouts | 5s / 3s / 3s |
| `WithPoolConfig(size, minIdle)` | Connection pool | **100 / 20** |
| `WithProtocol(version)` | RESP protocol (2 or 3) | **3** |
| `WithTLSConfig(*tls.Config)` | Custom TLS config | — |
| `WithCircuitBreaker(settings)` | Circuit breaker for all commands | sensible defaults |
| `WithHealthCheckInterval(interval)` | Health check frequency | 15s |
| `WithHealthChecker(name, checker)` | External health reporter | — |
| `WithEnableCommandLogging(enabled)` | Per-command debug logging | `false` |
| `WithConnectRetryMaxElapsed(timeout)` | Max initial connect retry time | 5s |

---

## Metrics

- `dragonfly_availability{address,db}` — gauge (1 = healthy, 0 = down)
- `dragonfly_ping_latency_seconds{address,db}` — histogram (successful pings only)

Metrics are set to `0` on `Close()`.

---

## Circuit Breaker

Applied to **every command and pipeline** via a go-redis hook, not only during initial connect.

```go
breaker := client.CircuitBreaker() // manual access
```

---

## Error Handling

```go
dragonfly.ErrZAdd(err)
dragonfly.ErrCmd(err, "HGETALL")
```

All errors use `%w` wrapping. Use `errors.Is(err, dragonfly.Nil)` for missing keys.

---

## Testing

```bash
go test ./...
```

Tests use `miniredis` for fast local runs. For integration tests, point at a real DragonflyDB instance.

---

## License

MIT License – © Raman Zaitsau [@jwm1rr0rb10](https://github.com/jwm1rr0rb10)