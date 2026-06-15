package apperror

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// NewInternalError creates a new internal system error.
func NewInternalError(systemCode string, options ...Option) *AppError {
	return newAppError(errInternalSystemCode, systemCode, options...)
}

// NewBadRequestError creates a new bad request error.
func NewBadRequestError(systemCode string, options ...Option) *AppError {
	return newAppError(errBadRequestCode, systemCode, options...)
}

// NewValidationError creates a new validation error.
func NewValidationError(systemCode string, options ...Option) *AppError {
	return newAppError(errValidationCode, systemCode, options...)
}

// NewNotFoundError creates a new not-found error.
func NewNotFoundError(systemCode string, options ...Option) *AppError {
	return newAppError(errNotFoundCode, systemCode, options...)
}

// NewUnauthorizedError creates a new unauthorized error.
func NewUnauthorizedError(systemCode string, options ...Option) *AppError {
	return newAppError(errUnauthorizedCode, systemCode, options...)
}

// NewForbiddenError creates a new forbidden error.
func NewForbiddenError(systemCode string, options ...Option) *AppError {
	return newAppError(errForbiddenCode, systemCode, options...)
}

// NewConditionFailedError creates a new precondition-failed error.
func NewConditionFailedError(systemCode string, options ...Option) *AppError {
	return newAppError(errConditionFailedCode, systemCode, options...)
}

// Option is a functional option for configuring an *AppError.
type Option func(*AppError)

// WithErr wraps an underlying error.
func WithErr(err error) Option {
	return func(ae *AppError) { ae.Err = err }
}

// WithMessage sets the human-readable error message.
func WithMessage(message string) Option {
	return func(ae *AppError) { ae.Message = message }
}

// WithDomain sets the error domain.
func WithDomain(domain string) Option {
	return func(ae *AppError) { ae.Domain = domain }
}

// WithCode sets the application-specific numeric error code.
func WithCode(code uint32) Option {
	return func(ae *AppError) { ae.Code = code }
}

// WithFields attaches field-level error details.
func WithFields(fields ErrorFields) Option {
	return func(ae *AppError) { ae.Fields = fields }
}

// WithTraceID manually sets a trace ID.
func WithTraceID(traceID string) Option {
	return func(ae *AppError) { ae.TraceID = traceID }
}

// WithTrace extracts the OpenTelemetry trace ID from context during construction.
func WithTrace(ctx context.Context) Option {
	return func(ae *AppError) {
		if span := trace.SpanContextFromContext(ctx); span.HasTraceID() {
			ae.TraceID = span.TraceID().String()
		}
	}
}
