package logging

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"

	"github.com/jwm1rr0rb10/libraries/backend/golang/tracing"
)

const (
	requestIDLogKey = "request_id"
	requestIDHeader = "X-Request-ID"
	traceIDLogKey   = "trace_id"
	spanIDLogKey    = "span_id"
)

// responseRecorder wraps http.ResponseWriter to capture status code and written bytes.
type responseRecorder struct {
	http.ResponseWriter
	status  int
	written int
}

func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *responseRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (r *responseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("response writer does not support hijacking")
	}
	return hijacker.Hijack()
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}

	n, err := r.ResponseWriter.Write(b)
	r.written += n
	return n, err
}

// generateRequestID creates a secure random ID when none is provided.
func generateRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func requestLogger(ctx context.Context, method, endpoint, remoteAddr, requestID string) *Logger {
	mLogger := L(ctx).With(
		slog.String("method", method),
		slog.String("endpoint", endpoint),
	)

	if requestID != "" {
		mLogger = mLogger.With(slog.String(requestIDLogKey, requestID))
	}
	if remoteAddr != "" {
		mLogger = mLogger.With(slog.String("remote_addr", remoteAddr))
	}

	if span := trace.SpanContextFromContext(ctx); span.IsValid() {
		traceID := span.TraceID().String()
		spanID := span.SpanID().String()
		mLogger = mLogger.With(
			slog.String(traceIDLogKey, traceID),
			slog.String(spanIDLogKey, spanID),
		)
		tracing.TraceValue(ctx, traceIDLogKey, traceID)
	}

	return mLogger
}

func logRequestCompleted(logger *Logger, status int, duration time.Duration, written int, err error) {
	attrs := []any{
		slog.Duration("duration", duration),
	}

	if status > 0 {
		attrs = append(attrs, slog.Int("status", status))
	}
	if written > 0 {
		attrs = append(attrs, slog.Int("bytes", written))
	}
	if err != nil {
		attrs = append(attrs, ErrAttr(err))
	}

	switch {
	case err != nil || status >= 500:
		logger.Error("request completed", attrs...)
	case status >= 400:
		logger.Warn("request completed", attrs...)
	default:
		logger.Info("request completed", attrs...)
	}
}

// Middleware logs HTTP requests and responses with request-scoped attributes.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := r.Context()

		reqID := r.Header.Get(requestIDHeader)
		if reqID == "" {
			reqID = generateRequestID()
		}

		endpoint := r.URL.Path
		if endpoint == "" {
			endpoint = r.URL.RequestURI()
		}

		mLogger := requestLogger(ctx, r.Method, endpoint, r.RemoteAddr, reqID)
		ctx = ContextWithLogger(ctx, mLogger)

		rec := &responseRecorder{ResponseWriter: w}
		w.Header().Set(requestIDHeader, reqID)

		next.ServeHTTP(rec, r.WithContext(ctx))

		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}

		logRequestCompleted(mLogger, status, time.Since(start), rec.written, nil)
	})
}

// WithTraceIDInLogger enriches gRPC requests with trace and request-scoped logger attributes.
func WithTraceIDInLogger() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		start := time.Now()
		mLogger := requestLogger(ctx, info.FullMethod, info.FullMethod, "", "")
		ctx = ContextWithLogger(ctx, mLogger)

		resp, err = handler(ctx, req)
		logRequestCompleted(mLogger, 0, time.Since(start), 0, err)

		return resp, err
	}
}
