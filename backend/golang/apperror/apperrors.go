// Package apperror provides a standardized, structured error type (*AppError) for Go microservices.
//
// Features:
//   - Typed errors mapped to gRPC and HTTP status codes
//   - Rich gRPC details (ErrorInfo with "SYSTEMCODE-CODE" reason + BadRequest field violations)
//   - OpenTelemetry trace ID attachment
//   - JSON marshaling for HTTP responses
//   - gRPC interceptor with automatic logging + Sentry reporting
//   - Client-side helper to map gRPC ErrorInfo.Reason back to domain errors
//   - Full support for errors.Is / errors.As / errors.Unwrap
//
// Usage example (server):
//
//	err := NewNotFoundError("PS", WithCode(404), WithMessage("user not found"), WithDomain("users"))
//	err = err.WithTrace(ctx).WithFields(ErrorFields{"user_id": "123"})
//
// Usage example (client):
//
//	st, _ := status.FromError(grpcErr)
//	if mapped := ErrorInfoFromDetails(st, reasonHandlers); mapped != nil { ... }
package apperror

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

// ErrorFields holds field-specific validation or context messages.
type ErrorFields map[string]string

// AppError is the central structured error type.
type AppError struct {
	Err        error       `json:"-"`
	Message    string      `json:"message"`
	Domain     string      `json:"domain,omitempty"`
	SystemCode string      `json:"system_code,omitempty"`
	Type       Type        `json:"type"`
	Code       uint32      `json:"code"`
	Fields     ErrorFields `json:"fields,omitempty"`
	TraceID    string      `json:"trace_id,omitempty"`
}

// WithFields attaches field-level details (chaining friendly).
func (e *AppError) WithFields(fields ErrorFields) *AppError {
	e.Fields = fields
	return e
}

// newAppError is the internal constructor.
func newAppError(errType Type, systemCode string, options ...Option) *AppError {
	if systemCode == "" {
		systemCode = "UNKNOWN" // safety validation
	}

	ae := &AppError{
		Type:       errType,
		SystemCode: systemCode,
	}

	for _, opt := range options {
		opt(ae)
	}

	if ae.Err == nil {
		if ae.Message != "" {
			ae.Err = errors.New(ae.Message)
		} else {
			ae.Err = errors.New("unknown error")
		}
	} else if ae.Message == "" {
		ae.Message = ae.Err.Error()
	}

	return ae
}

// Error returns a detailed string representation.
func (e *AppError) Error() string {
	var b strings.Builder
	b.WriteString(e.Message)

	if e.Code != 0 || e.SystemCode != "" {
		fmt.Fprintf(&b, " (code: %s-%d)", e.SystemCode, e.Code)
	}

	if len(e.Fields) > 0 {
		b.WriteString(" | fields: ")
		first := true
		for k, v := range e.Fields {
			if !first {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s=%s", k, v)
			first = false
		}
	}

	if e.TraceID != "" {
		fmt.Fprintf(&b, " [trace_id: %s]", e.TraceID)
	}

	return b.String()
}

// WithTrace attaches OpenTelemetry trace ID.
func (e *AppError) WithTrace(ctx context.Context) *AppError {
	if span := trace.SpanContextFromContext(ctx); span.HasTraceID() {
		e.TraceID = span.TraceID().String()
	}
	return e
}

// Unwrap supports errors.Unwrap.
func (e *AppError) Unwrap() error { return e.Err }

// Is implements errors.Is support.
func (e *AppError) Is(target error) bool {
	if target == nil {
		return false
	}
	if other, ok := target.(*AppError); ok {
		return e.Type == other.Type && e.Code == other.Code && e.SystemCode == other.SystemCode
	}
	return false
}

// As implements errors.As support.
func (e *AppError) As(target any) bool {
	if target == nil {
		return false
	}
	if v, ok := target.(**AppError); ok {
		*v = e
		return true
	}
	return false
}

// Marshal returns JSON representation (without wrapped Err).
func (e *AppError) Marshal() []byte {
	bytes, err := json.Marshal(e)
	if err != nil {
		return nil
	}
	return bytes
}
