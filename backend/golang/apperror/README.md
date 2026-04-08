# apperror **A production-ready, structured error library for Go microservices with full gRPC and HTTP support, rich details, OpenTelemetry tracing, and excellent developer experience.**

This library provides a clean, opinionated `*AppError` type that works seamlessly with gRPC, HTTP, OpenTelemetry, Sentry, and JSON APIs. It eliminates error-handling boilerplate while giving you standardized, traceable, and beautiful errors out of the box.

---

## ✨ Features
- **Single source of truth** — one `*AppError` type for everything
- **First-class gRPC support** — automatic `GRPCStatus()` with `ErrorInfo` (SYSTEMCODE-CODE) and `BadRequest` field violations
- **HTTP ready** — automatic status codes, JSON marshaling, and `FromError()` helper
- **Full compatibility** with `errors.Is` / `errors.As` / `errors.Unwrap`
- **OpenTelemetry trace ID** attachment via `WithTrace(ctx)`
- **gRPC Unary Interceptor** with automatic logging and Sentry reporting
- **Client-friendly helpers** — `FromGRPCStatus()` and `ErrorInfoFromDetails()`
- **Clean functional options** API (`WithMessage`, `WithFields`, `WithCode`, etc.)
- **Rich, readable** `Error()` string representation (includes code, fields, trace)
- **Zero external dependencies** except standard gRPC, protobuf and OpenTelemetry (already in your stack)
- **Production proven**, fully tested and well documented

---

## 📦 Installation
```bash
go get -u github.com/ogamor69wm1rr0rb/libraries/backend/golang/apperror
```

---

## 🚀 Quick Start
```go
package main

import (
	"context"
	"net/http"

	"google.golang.org/grpc"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/apperror"
)

func main() {
	// Server example
	err := apperror.NewNotFoundError("PS",
		apperror.WithCode(404),
		apperror.WithMessage("user not found"),
		apperror.WithDomain("users"),
	).WithTrace(ctx).WithFields(apperror.ErrorFields{"user_id": "123"})

	// gRPC response
	return nil, err.GRPCStatus()

	// HTTP response
	if appErr, ok := apperror.FromError(err); ok {
		http.Error(w, string(appErr.Marshal()), appErr.HTTPStatus())
	}
}
```

---

## ⚙️ Configuration
All errors are created via functional options. No global config needed — just pass options when creating.
### Available Option functions

| Option             | Type | Description                                         |
|:-------------------|:-----|:----------------------------------------------------|
| WithMessage(msg)   |string| Human-readable error message                        |
| WithCode(code)     |uint32| Application-specific error code                     |
| WithDomain(domain) |string| "Bounded context / service name (e.g. ""payment"")" |
| WithFields(fields) |ErrorFields| Field-level violations                              |
| WithErr(err)       |error| Wrap underlying error                               |
| WithTraceID(id)    |string| Manual trace ID                                     |
| WithTrace(ctx)     |context.Context| Auto-extract OpenTelemetry trace ID                 |

---

## 📝 Core API
### Creating errors
```go
err := apperror.NewNotFoundError("PS",
    apperror.WithCode(404),
    apperror.WithMessage("user not found"),
    apperror.WithDomain("users"),
)

err = err.WithTrace(ctx).WithFields(apperror.ErrorFields{
    "user_id": "123",
})
```

### Logger-style helpers (context-aware)
```go
l := apperror.L(ctx)           // not needed — use directly
// Use WithTrace and WithFields for observability
```

### Context & Trace

```go
err = apperror.NewInternalError("SVC", apperror.WithMessage("boom")).
    WithTrace(ctx)   // automatically adds trace_id
```

---

## 🌐 HTTP Support

```go
if appErr, ok := apperror.FromError(err); ok {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(appErr.HTTPStatus())
    w.Write(appErr.Marshal())
}
```

`(*AppError).HTTPStatus()` automatically maps to correct HTTP code (`400`, `404`, `500`, etc.).

---

## 🔌 gRPC Support
### Server interceptor

```go
grpcServer := grpc.NewServer(
    grpc.UnaryInterceptor(apperror.GRPCUnaryInterceptor("MY-SVC")),
)
```

The interceptor automatically:

- Logs failed requests
- Preserves original `*AppError`
- Converts unknown errors to internal + reports to Sentry

### Rich gRPC details
Every `*AppError` implements `GRPCStatus()` and includes:

- `ErrorInfo` with Reason: `"PS-404"`
- `BadRequest` with field violations (if `WithFields` was used)

## Client helpers

```go
st, _ := status.FromError(grpcErr)

// Option 1: map to domain error
mappedErr := apperror.ErrorInfoFromDetails(st, reasonHandlers)

// Option 2: restore full *AppError
if ae, ok := apperror.FromGRPCStatus(st); ok {
    // work with ae as normal AppError
}
```

---

## 🧪 Testing
The library includes comprehensive tests:
```bash
go test ./... -v
```

See helper_grpc_test.go and apperrors_test.go (if added) for examples of testing GRPCStatus, FromGRPCStatus, and option chaining.

---

## 🛠️ Best Practices

- Always use WithTrace(ctx) in handlers and services
- Prefer WithFields instead of putting data in the message
- Use specific constructors (NewNotFoundError, NewValidationError, etc.)
- Let the interceptor handle unknown errors — never return plain errors.New
- On the client side use FromGRPCStatus or ErrorInfoFromDetails for clean error mapping
- Enable Sentry — the interceptor does it automatically for unknown errors

---

## 🤝 Contributing
Contributions are welcome! Feel free to open issues or PRs for:

- Additional HTTP middleware examples (Gin, Fiber, Echo)
- More client helpers
- Extended FromGRPCStatus type mapping
- Extra tests or benchmarks

---

## 📄 License

[MIT License](https://github.com/jwm1rr0rb10/libraries/blob/main/backend/golang/LICENSE) – © Raman Zaitsau [@jwm1rrr0rb10](https://github.com/jwm1rr0rb10)

---

Made with ❤️ for Go teams who want clean, observable, and delightful error handling.