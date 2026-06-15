package apperror

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

func TestWithFieldsDoesNotMutateOriginal(t *testing.T) {
	original := NewValidationError("PS", WithMessage("invalid input"))
	updated := original.WithFields(ErrorFields{"email": "required"})

	assert.Nil(t, original.Fields)
	assert.Equal(t, ErrorFields{"email": "required"}, updated.Fields)
}

func TestWithTraceDoesNotMutateOriginal(t *testing.T) {
	original := NewBadRequestError("PS", WithMessage("bad"))
	traceID := trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	ctx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
	}))

	updated := original.WithTrace(ctx)

	assert.Empty(t, original.TraceID)
	assert.Equal(t, traceID.String(), updated.TraceID)
}

func TestWithTraceOption(t *testing.T) {
	traceID := trace.TraceID{16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	ctx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
	}))

	err := NewNotFoundError("PS", WithCode(404), WithMessage("missing"), WithTrace(ctx))
	assert.Equal(t, traceID.String(), err.TraceID)
}

func TestHTTPErrorReturnsCopy(t *testing.T) {
	original := NewNotFoundError("PS", WithCode(404), WithFields(ErrorFields{"id": "1"}))
	copy := original.HTTPError()

	copy.Fields["id"] = "2"
	assert.Equal(t, "1", original.Fields["id"])
}

func TestFromError(t *testing.T) {
	base := NewForbiddenError("AUTH", WithCode(403), WithMessage("denied"))
	wrapped := fmt.Errorf("wrapped: %w", base)

	got, ok := FromError(wrapped)
	require.True(t, ok)
	assert.Equal(t, uint32(403), got.Code)
	assert.Equal(t, "denied", got.Message)
	assert.NotSame(t, base, got)
}

func TestErrorsIsAndAs(t *testing.T) {
	err := NewNotFoundError("PS", WithCode(404))
	target := NewNotFoundError("PS", WithCode(404))

	assert.True(t, errors.Is(err, target))
	assert.False(t, errors.Is(err, NewNotFoundError("PS", WithCode(405))))

	var appErr *AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, errNotFoundCode, appErr.Type)
}

func TestHTTPStatusByType(t *testing.T) {
	tests := []struct {
		name        string
		constructor func(string, ...Option) *AppError
		wantStatus  int
	}{
		{"internal", NewInternalError, http.StatusInternalServerError},
		{"bad request", NewBadRequestError, http.StatusBadRequest},
		{"validation", NewValidationError, http.StatusBadRequest},
		{"not found", NewNotFoundError, http.StatusNotFound},
		{"unauthorized", NewUnauthorizedError, http.StatusUnauthorized},
		{"forbidden", NewForbiddenError, http.StatusForbidden},
		{"condition failed", NewConditionFailedError, http.StatusPreconditionFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.constructor("PS", WithMessage("msg"))
			assert.Equal(t, tt.wantStatus, err.HTTPStatus())
		})
	}
}

func TestGRPCStatusRoundTrip(t *testing.T) {
	original := NewValidationError(
		"MY-SVC",
		WithCode(422),
		WithMessage("validation failed"),
		WithDomain("users"),
		WithFields(ErrorFields{
			"email": "invalid format",
			"name":  "required",
		}),
		WithTraceID("trace-123"),
	)

	st := original.GRPCStatus()
	require.Equal(t, codes.InvalidArgument, st.Code())
	require.Equal(t, "validation failed", st.Message())

	restored, ok := FromGRPCStatus(st)
	require.True(t, ok)
	assert.Equal(t, "MY-SVC", restored.SystemCode)
	assert.Equal(t, uint32(422), restored.Code)
	assert.Equal(t, "users", restored.Domain)
	assert.Equal(t, "trace-123", restored.TraceID)
	assert.Equal(t, errBadRequestCode, restored.Type)
	assert.Equal(t, ErrorFields{
		"email": "invalid format",
		"name":  "required",
	}, restored.Fields)
}

func TestParseReason(t *testing.T) {
	tests := []struct {
		reason     string
		systemCode string
		code       uint32
	}{
		{"PS-404", "PS", 404},
		{"MY-SVC-422", "MY-SVC", 422},
		{"UNKNOWN", "UNKNOWN", 0},
		{"", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.reason, func(t *testing.T) {
			systemCode, code := parseReason(tt.reason)
			assert.Equal(t, tt.systemCode, systemCode)
			assert.Equal(t, tt.code, code)
		})
	}
}

func TestMarshalJSON(t *testing.T) {
	err := NewNotFoundError("PS", WithCode(404), WithMessage("missing"), WithTraceID("abc"))
	data, marshalErr := err.MarshalJSON()
	require.NoError(t, marshalErr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal(data, &payload))
	assert.Equal(t, "missing", payload["message"])
	assert.Equal(t, "PS", payload["system_code"])
	assert.Equal(t, float64(404), payload["code"])
	assert.Equal(t, "abc", payload["trace_id"])
	_, hasErrField := payload["err"]
	assert.False(t, hasErrField)
}

func TestGRPCStatusIncludesErrorInfoAndBadRequest(t *testing.T) {
	err := NewBadRequestError("PS", WithCode(400), WithMessage("bad"), WithFields(ErrorFields{"id": "invalid"}))
	st := err.GRPCStatus()

	var hasErrorInfo bool
	var hasBadRequest bool
	for _, detail := range st.Details() {
		switch detail.(type) {
		case *errdetails.ErrorInfo:
			hasErrorInfo = true
		case *errdetails.BadRequest:
			hasBadRequest = true
		}
	}

	assert.True(t, hasErrorInfo)
	assert.True(t, hasBadRequest)
}

func TestTypeString(t *testing.T) {
	assert.Equal(t, "NotFound", errNotFoundCode.String())
	assert.Equal(t, "Validation", errValidationCode.String())
}
