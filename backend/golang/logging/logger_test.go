package logging

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

func TestNewLogger(t *testing.T) {
	var buf bytes.Buffer

	l := NewLogger(
		WithDevMode(true),
		WithLevel("debug"),
		WithWriter(&buf),
		WithSetDefault(false),
	)
	if l == nil {
		t.Fatal("logger is nil")
	}

	l.Debug("debug test")
	l.Info("info test")

	if buf.Len() == 0 {
		t.Error("expected output to buffer")
	}
}

func TestLNilContext(t *testing.T) {
	if L(nil) == nil {
		t.Fatal("expected default logger for nil context")
	}
}

func TestContextWithAttrs(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithDevMode(true),
		WithWriter(&buf),
		WithSetDefault(false),
	)

	ctx := ContextWithLogger(context.Background(), logger)
	ctx = ContextWithAttrs(ctx, StringAttr("request_id", "abc"))
	L(ctx).Info("hello")

	output := buf.String()
	if !strings.Contains(output, "request_id=abc") {
		t.Fatalf("expected request_id in logs, got %q", output)
	}
}

func TestMiddleware(t *testing.T) {
	var buf bytes.Buffer
	NewLogger(
		WithDevMode(true),
		WithWriter(&buf),
		WithSetDefault(true),
	)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	req := httptest.NewRequest(http.MethodGet, "/test?token=secret", nil)
	w := httptest.NewRecorder()

	Middleware(next).ServeHTTP(w, req)

	if w.Header().Get(requestIDHeader) == "" {
		t.Fatal("expected X-Request-ID header")
	}
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	output := buf.String()
	if strings.Contains(output, "token=secret") {
		t.Fatal("query params should not be logged")
	}
	if !strings.Contains(output, `endpoint=/test`) {
		t.Fatalf("expected endpoint path in logs, got %q", output)
	}
}

func TestMiddlewareStatusLevels(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantLevel  string
	}{
		{name: "success", statusCode: http.StatusOK, wantLevel: "INFO"},
		{name: "client error", statusCode: http.StatusBadRequest, wantLevel: "WARN"},
		{name: "server error", statusCode: http.StatusInternalServerError, wantLevel: "ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			NewLogger(
				WithDevMode(true),
				WithWriter(&buf),
				WithSetDefault(true),
			)

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			})

			req := httptest.NewRequest(http.MethodGet, "/status", nil)
			w := httptest.NewRecorder()
			Middleware(next).ServeHTTP(w, req)

			output := buf.String()
			if !strings.Contains(output, "level="+tt.wantLevel) {
				t.Fatalf("expected level %s, got %q", tt.wantLevel, output)
			}
		})
	}
}

func TestMiddlewarePreservesRequestID(t *testing.T) {
	var buf bytes.Buffer
	NewLogger(
		WithDevMode(true),
		WithWriter(&buf),
		WithSetDefault(true),
	)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/id", nil)
	req.Header.Set(requestIDHeader, "fixed-id")
	w := httptest.NewRecorder()

	Middleware(next).ServeHTTP(w, req)

	if w.Header().Get(requestIDHeader) != "fixed-id" {
		t.Fatalf("expected preserved request id, got %q", w.Header().Get(requestIDHeader))
	}
	if !strings.Contains(buf.String(), "request_id=fixed-id") {
		t.Fatalf("expected request id in logs, got %q", buf.String())
	}
}

func TestWithTraceIDInLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithDevMode(true),
		WithWriter(&buf),
		WithSetDefault(false),
	)

	traceID := trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	ctx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
	}))
	ctx = ContextWithLogger(ctx, logger)

	interceptor := WithTraceIDInLogger()
	_, err := interceptor(
		ctx,
		struct{}{},
		&grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"},
		func(ctx context.Context, req interface{}) (interface{}, error) {
			L(ctx).Info("inside handler")
			return nil, errors.New("boom")
		},
	)
	if err == nil {
		t.Fatal("expected handler error")
	}

	output := buf.String()
	if !strings.Contains(output, traceID.String()) {
		t.Fatalf("expected trace id in logs, got %q", output)
	}
	if !strings.Contains(output, "level=ERROR") {
		t.Fatalf("expected error log for failed request, got %q", output)
	}
}

func TestErrAttr(t *testing.T) {
	attr := ErrAttr(errors.New("failed"))
	if attr.Key != "error" {
		t.Fatalf("unexpected key %q", attr.Key)
	}
}
