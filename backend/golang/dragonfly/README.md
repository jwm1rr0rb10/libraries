# DragonflyDB Client – Production-Grade Go Library

**A robust, observable, and production-ready client for DragonflyDB** built on top of `github.com/redis/go-redis/v9`.

DragonflyDB is a high-performance, Redis-compatible in-memory database designed for modern multi-core hardware. It often delivers **5-25x higher throughput** than Redis on the same hardware while using less memory.

This library brings all the production features you love from the Redis client (circuit breaker, health checks, Prometheus metrics, structured logging, exponential backoff) to DragonflyDB.

Perfect for **High-Frequency Trading (HFT)**, real-time market data, order books, caching, and high-concurrency workloads.

---

## ✨ Why DragonflyDB + This Client?

- **Multi-threaded architecture** — utilizes all CPU cores (unlike single-threaded Redis)
- **Higher throughput & lower latency** on modern hardware
- **Lower memory usage** for the same workload
- **Full Redis protocol compatibility** — drop-in replacement
- **Excellent for HFT / Algo Trading**:
    - Fast order book management (Sorted Sets)
    - High-frequency market data ingestion
    - Real-time signals and risk management
    - Pub/Sub for low-latency event distribution

This client is **100% API compatible** with the popular Redis client in this repository.

---

## ✨ Features

- **Circuit Breaker** (`sony/gobreaker`) – protects against cascading failures
- **Background Health Checks** – periodic Ping with Prometheus metrics
- **Prometheus Observability** – `dragonfly_availability` + `dragonfly_ping_latency_seconds`
- **External Health Checker** – easy integration with Kubernetes readiness/liveness probes
- **Exponential Backoff** (`cenkalti/backoff/v5`) on initial connection
- **Structured Logging** (`log/slog`) – debug and error levels only
- **Optional Command Logging** – disabled by default (no log spam in production)
- **TLS 1.2+ Support**
- **Functional Options** pattern – clean and extensible configuration
- **Full go-redis/v9 compatibility** – all methods available via embedding (`client.Get()`, `client.ZAdd()`, etc.)
- **Clean error wrappers** – `ErrZAdd`, `ErrLPush`, etc. with "dragonfly:" prefix
- **Type-safe command result aliases**

---

## 📦 Installation

```bash
go get github.com/jwm1rr0rb10/libraries/backend/golang/dragonfly
```

## 🚀 Quick Start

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

	cfg := dragonfly.NewDragonflyConfig(
		"dragonfly:6379",           // address (DragonflyDB or Redis)
		"super-secret-password",    // password
		0,                          // DB
		false,                      // TLS
		dragonfly.WithTimeoutConfig(5*time.Second, 3*time.Second, 3*time.Second),
		dragonfly.WithPoolConfig(100, 20),           // larger pool recommended for Dragonfly
		dragonfly.WithHealthCheckInterval(10*time.Second),
		dragonfly.WithEnableCommandLogging(false),
	)

	client, err := dragonfly.NewClient(ctx, cfg)
	if err != nil {
		slog.Error("Failed to create DragonflyDB client", "error", err)
		os.Exit(1)
	}
	defer client.Close()

	// Use exactly like go-redis/v9
	pong, err := client.Ping(ctx).Result()
	if err != nil {
		slog.Error("DragonflyDB ping failed", "error", err)
		return
	}
	slog.Info("DragonflyDB connected", "pong", pong)

	// Example: Order book style usage (great for HFT)
	client.ZAdd(ctx, "orderbook:BTCUSDT:bids", redis.Z{Score: 65000.5, Member: "order-123"})
}
```

---

# DragonflyDB Client – Configuration & Usage

## 📋 Configuration

Use `NewDragonflyConfig` + functional options.

### Available Options (same as Redis client)

| Option                                 | Description                                                               | Default                   |
|:---------------------------------------|:--------------------------------------------------------------------------|:--------------------------|
| `WithTimeoutConfig(dial, read, write)` | Connection timeouts                                                       | 5s / 3s / 3s              |
| `WithPoolConfig(size, minIdle)`        | Connection pool (increase for Dragonfly high throughput)                  | 20 / 5                    |
| `WithCircuitBreaker(settings)`         | Custom circuit breaker                                                    | sensible defaults         |
| `WithHealthCheckInterval(interval)`    | Health check frequency                                                    | 15s                       |
| `WithHealthChecker(name, checker)`     | External health reporter (K8s, etc.)                                      | —                         |
| `WithEnableCommandLogging(enabled)`    | Detailed command logging (debug only)                                     | `false`                   |
| `WithConnectRetryMaxElapsed(timeout)`  | Max time for initial connection retries                                   | 5s                        |

> **Recommendation for HFT / high load**: Use larger `PoolSize` (50–200) because DragonflyDB handles high concurrency extremely well.

---

## 🩺 Health Checks & Metrics

Metrics are exposed automatically:

- `dragonfly_availability{address,db}` — gauge (1 = healthy, 0 = down)
- `dragonfly_ping_latency_seconds{address,db}` — histogram

External health checker supported via `dragonfly.HealthChecker` interface (perfect for Kubernetes).

---

## 🔄 Circuit Breaker

Uses `sony/gobreaker`. Applied on initial connection. You can also access it manually if needed.

---

## 📝 Logging

- Uses Go 1.21+ `log/slog`
- Production safe by default
- Health check errors are throttled
- Panics in background goroutines are recovered

Enable verbose command logging only for debugging:

```go
dragonfly.WithEnableCommandLogging(true)
```

---

## ❌ Error Handling

```go
dragonfly.ErrZAdd(err)
dragonfly.ErrZRange(err)
dragonfly.ErrLPush(err)
dragonfly.ErrRPush(err)
dragonfly.ErrLPop(err)
dragonfly.ErrSAdd(err)
dragonfly.ErrCmd(err, "HGETALL")
```

All errors use `%w` wrapping.

---

## ⏹️ Graceful Shutdown

```go
client, _ := dragonfly.NewClient(ctx, cfg)
defer client.Close()
```

---

## 🧪 Testing

You can use **miniredis** (already in `go.mod`) or a real DragonflyDB / Redis instance for tests. The client is fully compatible.

---

## 📊 Example Prometheus Metrics

```text
# HELP dragonfly_availability DragonflyDB connection availability
# TYPE dragonfly_availability gauge
dragonfly_availability{address="dragonfly:6379",db="0"} 1

# HELP dragonfly_ping_latency_seconds DragonflyDB ping latency distribution
# TYPE dragonfly_ping_latency_seconds histogram
```

---

## 🔧 Advanced Usage

### Custom Circuit Breaker

```go
cbSettings := gobreaker.Settings{
	Name:          "my-dragonfly",
	MaxRequests:   20,
	Interval:      30 * time.Second,
	Timeout:       5 * time.Second,
	ReadyToTrip:   func(counts gobreaker.Counts) bool {
		return counts.ConsecutiveFailures > 5
	},
}
cfg := dragonfly.NewDragonflyConfig(..., dragonfly.WithCircuitBreaker(cbSettings))
```

---

## 📌 Compatibility

- Go 1.21+
- DragonflyDB (any recent version)
- Redis (also works as drop-in)
- go-redis/v9
- All dependencies from the original Redis client in this org

---

## 📄 License

MIT License – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

**Made with ❤️ for high-performance, high-availability trading systems and modern infrastructure.**

DragonflyDB + this client = one of the best stacks for high-frequency trading and real-time systems in 2026.