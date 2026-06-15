package tracing

import (
	"fmt"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"
)

// Middleware adds OpenTelemetry tracing to HTTP handlers.
// Span name format: "METHOD /path".
func Middleware(next http.Handler) http.Handler {
	return otelhttp.NewHandler(
		next,
		"http",
		otelhttp.WithPropagators(otel.GetTextMapPropagator()),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			path := r.URL.Path
			if path == "" {
				path = r.RequestURI
			}
			return fmt.Sprintf("%s %s", r.Method, path)
		}),
	)
}

// WithServerTracing returns a gRPC server option with OpenTelemetry tracing.
func WithServerTracing() grpc.ServerOption {
	return grpc.StatsHandler(
		otelgrpc.NewServerHandler(
			otelgrpc.WithPropagators(otel.GetTextMapPropagator()),
		),
	)
}

// WithClientTracing returns a gRPC client option with OpenTelemetry tracing.
func WithClientTracing() grpc.DialOption {
	return grpc.WithStatsHandler(
		otelgrpc.NewClientHandler(
			otelgrpc.WithPropagators(otel.GetTextMapPropagator()),
		),
	)
}

// WithAllTracing returns the recommended tracing options for a gRPC server.
func WithAllTracing() []grpc.ServerOption {
	return []grpc.ServerOption{WithServerTracing()}
}
