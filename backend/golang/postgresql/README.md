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
go get github.com/ogamor69wm1rr0rb/libraries/backend/golang/psql
```

The library depends on:

- github.com/jackc/pgx/v5
- github.com/jackc/pgx/v5/pgxpool
- (optional) your own HealthChecker and metrics implementation

After adding the module, run:
```bash
go mod tidy
```

