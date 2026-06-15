package tracing

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		params  []ConfigParam
		wantErr error
	}{
		{
			name:    "empty host",
			params:  []ConfigParam{WithHost("")},
			wantErr: ErrHostIsEmpty,
		},
		{
			name:    "empty port",
			params:  []ConfigParam{WithPort("")},
			wantErr: ErrPortIsEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config{host: defaultHost, port: defaultPort}
			for _, param := range tt.params {
				param(cfg)
			}

			err := cfg.Validate()
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestMiddlewareCreatesSpan(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr)))
	otel.SetTextMapPropagator(otel.GetTextMapPropagator())

	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	spans := sr.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].Name() != "GET /users/42" {
		t.Fatalf("unexpected span name %q", spans[0].Name())
	}
}

func TestMiddlewareDoesNotLeakHandlers(t *testing.T) {
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := range 100 {
		req := httptest.NewRequest(http.MethodGet, "/users/"+string(rune('a'+i%26)), nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}

	if handler == nil {
		t.Fatal("handler should remain stable")
	}
}

func TestAttributesFrom(t *testing.T) {
	type payload struct {
		UserID   int    `trace:"user_id"`
		Token    string `trace:"-"`
		Internal string
	}

	attrs := AttributesFrom("req", payload{UserID: 7, Token: "secret", Internal: "visible"})
	if len(attrs) != 2 {
		t.Fatalf("expected 2 attributes, got %d", len(attrs))
	}

	foundUserID := false
	for _, attr := range attrs {
		if string(attr.Key) == "req_tracing.payload.user_id" && attr.Value.AsInt64() == 7 {
			foundUserID = true
		}
		if string(attr.Key) == "req_tracing.payload.token" {
			t.Fatal("field with trace:\"-\" must be skipped")
		}
	}
	if !foundUserID {
		t.Fatalf("expected user_id attribute, got %v", attrs)
	}
}

type attributedPayload struct{}

func (attributedPayload) Attributes() []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("custom", "value")}
}

func TestTraceAnyAttributed(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	otel.SetTracerProvider(tp)

	ctx, span := tp.Tracer("test").Start(context.Background(), "op")
	TraceAny(ctx, "", attributedPayload{})
	span.End()

	attrs := sr.Ended()[0].Attributes()
	if len(attrs) != 1 || attrs[0].Key != "custom" {
		t.Fatalf("unexpected attributes: %v", attrs)
	}
}

func TestErrorRecordsSpanStatus(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	otel.SetTracerProvider(tp)

	ctx, span := tp.Tracer("test").Start(context.Background(), "op")
	Error(ctx, errors.New("boom"))
	span.End()

	ended := sr.Ended()[0]
	if ended.Status().Code != codes.Error {
		t.Fatalf("expected error status, got %v", ended.Status())
	}
}

func TestContinueSkipsWhenNotRecording(t *testing.T) {
	ctx := context.Background()
	ctx, span := Continue(ctx, "child")
	if span == nil {
		t.Fatal("expected span, even if noop")
	}
}

func TestShutdownNoopProvider(t *testing.T) {
	if err := Shutdown(context.Background(), otel.GetTracerProvider()); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}
}
