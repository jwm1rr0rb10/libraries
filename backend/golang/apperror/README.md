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