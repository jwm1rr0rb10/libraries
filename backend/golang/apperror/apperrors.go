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
	"sort"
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

// clone returns a shallow copy safe for chaining without mutating the original.
func (e *AppError) clone() *AppError {
	if e == nil {
		return nil
	}

	fields := make(ErrorFields, len(e.Fields))
	for k, v := range e.Fields {
		fields[k] = v
	}

	return &AppError{
		Err:        e.Err,
		Message:    e.Message,
		Domain:     e.Domain,
		SystemCode: e.SystemCode,
		Type:       e.Type,
		Code:       e.Code,
		Fields:     fields,
		TraceID:    e.TraceID,
	}
}

// WithFields returns a copy with field-level details attached.
func (e *AppError) WithFields(fields ErrorFields) *AppError {
	if e == nil {
		return nil
	}

	copied := e.clone()
	copied.Fields = fields
	return copied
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
		keys := make([]string, 0, len(e.Fields))
		for k := range e.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for i, k := range keys {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s=%s", k, e.Fields[k])
		}
	}

	if e.TraceID != "" {
		fmt.Fprintf(&b, " [trace_id: %s]", e.TraceID)
	}

	return b.String()
}

// WithTrace returns a copy with the OpenTelemetry trace ID attached.
func (e *AppError) WithTrace(ctx context.Context) *AppError {
	if e == nil {
		return nil
	}

	copied := e.clone()
	if span := trace.SpanContextFromContext(ctx); span.HasTraceID() {
		copied.TraceID = span.TraceID().String()
	}
	return copied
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

// MarshalJSON implements json.Marshaler.
func (e *AppError) MarshalJSON() ([]byte, error) {
	type alias AppError
	return json.Marshal((*alias)(e))
}

// Marshal returns JSON representation (without wrapped Err).
func (e *AppError) Marshal() []byte {
	bytes, err := e.MarshalJSON()
	if err != nil {
		return nil
	}
	return bytes
}
