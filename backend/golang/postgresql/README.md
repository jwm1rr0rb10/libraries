# PSQL
**Production-Ready PostgreSQL Client with Retries, Health Checks and High-Load Optimizations for Go Services**

`psql` is a lightweight, battle-tested wrapper around [`github.com/jackc/pgx/v5/pgxpool`](https://github.com/jackc/pgx) that provides a clean, configurable and highly reliable PostgreSQL client.  
It includes smart connection pooling, automatic retries with jitter, dual health monitoring, centralized error handling and production-grade defaults — everything you need for high-load backends without boilerplate.

It supports:
- High-performance connection pool with sensible defaults
- Retry logic with exponential backoff + jitter
- Dual health checking (generic `HealthChecker` + Prometheus-style metrics)
- Centralized PostgreSQL error wrapping and helpers
- Graceful shutdown
- Pretty SQL logging
- Safe DSN builder
- Binary query execution mode

Perfect for REST APIs, gRPC services, microservices or any backend that needs stable and observable PostgreSQL access.

## Features
- **Zero boilerplate** configuration with powerful `Option` pattern
- Production-optimized defaults (50/10 connections, 1h lifetime, etc.)
- Automatic retries on connection failures with jitter
- Two-level health monitoring (custom interface + metrics)
- Centralized error wrappers (`ErrCommit`, `ErrDoQuery`, etc.)
- Built-in unique violation detection and error parsing
- `PrettySQL` utility for clean query logging
- Safe DSN construction (proper escaping)
- Thread-safe and context-aware
- Full `pgxpool.Pool` compatibility (embedded)
- 100% English godoc documentation

## Installation
```bash
go get github.com/jwm1rr0rb10/libraries/backend/golang/psql
```

---

The library depends on:

- github.com/jackc/pgx/v5
- github.com/jackc/pgx/v5/pgxpool
- (optional) your own HealthChecker and metrics implementation

After adding the module, run:
```bash
go mod tidy
```

---

## Quick Start
### 1. Basic usage (recommended)
```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jwm1rr0rb10/libraries/backend/golang/psql"
)

func main() {
	ctx := context.Background()

	// Create config with options
	cfg, err := psql.NewConfig("postgres://user:pass@localhost:5432/mydb?sslmode=disable",
		psql.WithMaxAttempts(7),
		psql.WithBinaryExecMode(true),
		psql.WithConnectionPool(100, 20, 2*time.Hour),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Create client
	client, err := psql.NewClient(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// You can use client exactly like *pgxpool.Pool
	rows, err := client.Query(ctx, "SELECT id, name FROM users WHERE status = $1", "active")
	// ... your normal pgx code
}
```

### 2. Using DSN builder

```go
dsnCfg := &psql.DSNConfig{
	Username: "user",
	Password: "super@secret:pass",
	Host:     "db.example.com",
	Port:     "5432",
	Database: "mydb",
}
dsn := dsnCfg.ToPostgresDSN()

cfg, _ := psql.NewConfig(dsn)
```

### 3. Health checking + metrics
```go
// Example with custom health checker
type MyHealth struct{ /* ... */ }
func (h *MyHealth) SetStatus(name string, status bool, details interface{}) { /* ... */ }

cfg, _ := psql.NewConfig(dsn,
	psql.WithHealthChecker("postgres-main", &MyHealth{}),
	psql.WithIntervalCheck(15*time.Second),
)
```

---

## Core Concepts
### Config + Option pattern
All configuration is done through `NewConfig(dsn, options...)`.
You can override retries, pool settings, health checks, binary mode, etc.

### HealthChecker interface

```go
type HealthChecker interface {
	SetStatus(dependencyName string, status bool, details interface{})
}
```

Used by the library for background health reporting.

### Error handling
```go
if pgErr, ok := psql.IsErrUniqueViolation(err); ok {
	// handle unique violation
}

err = psql.ParsePgError(err) // nice formatted error
```

### PrettySQL

```go
clean := psql.PrettySQL(`
    SELECT * FROM users 
    WHERE id = $1
`)
```

---

## API Overview
### Main functions & types

| Function / Type            | Description                             |
|:---------------------------|:----------------------------------------|
| "NewConfig(dsn, opts...)"  | Parse DSN and apply options             |
| "NewClient(ctx, cfg)"      | Create ready-to-use connection pool     |
| (*Client).Close()          | Graceful shutdown                       |
| WithMaxAttempts            | Set retry attempts                      |
| WithMaxDelay               | Set maximum backoff delay               |
| WithBinaryExecMode         | Enable faster binary query mode         |
| WithHealthChecker          | Attach custom health reporter           |
| WithIntervalCheck          | Set health check interval               |
| WithConnectionPool         | Configure pool size and lifetime        |
| "ErrCommit, ErrDoQuery..." | Error wrappers with context             |
| IsErrUniqueViolation       | Check for unique violation              |
| ParsePgError               | Pretty-print PostgreSQL error details   |
| PrettySQL                  | Collapse whitespace for logs            |
| DSNConfig.ToPostgresDSN()  | Safe DSN builder                        |

`Client` embeds `*pgxpool.Pool`, so you get all `pgx methods` + the extra helpers.

---

## Complete Example (REST service)
```go
func initDB() (*psql.Client, error) {
	cfg, err := psql.NewConfig(os.Getenv("DATABASE_URL"),
		psql.WithMaxAttempts(10),
		psql.WithBinaryExecMode(true),
		psql.WithHealthChecker("postgres", healthChecker),
		psql.WithIntervalCheck(10*time.Second),
	)
	if err != nil {
		return nil, err
	}

	return psql.NewClient(context.Background(), cfg)
}

// In your handler:
rows, err := db.Query(ctx, "SELECT * FROM orders WHERE user_id = $1", userID)
```

---

## Testing
The repository contains tests covering:

- Config parsing
- Connection with retries
- Health check goroutines
- Error wrappers
D- SN builder escaping
- PrettySQL
- Graceful shutdown

Run tests:
```bash
go test ./... -race
```

---

## License

[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

### 🙌 Contributions

PRs and suggestions welcome! Feel free 




