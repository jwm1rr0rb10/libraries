package dragonfly

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/jwm1rr0rb10/libraries/backend/golang/metrics"
)

const (
	maxConsecutiveErrors = 5
)

var (
	dragonflyAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "dragonfly_availability",
			Help: "DragonflyDB connection availability (1 - available, 0 - unavailable)",
		},
		[]string{"address", "db"},
	)

	dragonflyLatency = metrics.NewHistogramVec(
		metrics.HistogramOpts{
			Name:    "dragonfly_ping_latency_seconds",
			Help:    "DragonflyDB ping latency distribution",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5},
		},
		[]string{"address", "db"},
	)
)

// markConnected sets availability metrics and external health status after a successful connect.
func markConnected(cfg *Config) {
	labels := []string{cfg.address, strconv.Itoa(cfg.db)}
	updateMetrics(labels, true, 0)
	updateHealthStatus(cfg, true)
}

// startHealthCheck runs periodic DragonflyDB health checks in a background goroutine.
func startHealthCheck(ctx context.Context, client *Client, cfg *Config) {
	labels := []string{cfg.address, strconv.Itoa(cfg.db)}
	consecutiveErrors := 0

	go func() {
		defer handlePanic("health check goroutine")

		ticker := time.NewTicker(cfg.GetHealthCheckInterval())
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				status, latency := checkConnection(ctx, client)
				updateMetrics(labels, status, latency)
				updateHealthStatus(cfg, status)

				if !status {
					consecutiveErrors++
					logError(cfg.address, consecutiveErrors)
				} else {
					consecutiveErrors = 0
				}

			case <-ctx.Done():
				slog.Info("Stopping DragonflyDB health checks", "address", cfg.address)
				return
			}
		}
	}()
}

// checkConnection performs Ping with a hard timeout.
func checkConnection(ctx context.Context, client *Client) (bool, time.Duration) {
	start := time.Now()

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err := client.Ping(pingCtx).Err()
	return err == nil, time.Since(start)
}

// updateMetrics updates Prometheus availability and latency metrics.
func updateMetrics(labels []string, available bool, latency time.Duration) {
	status := 0.0
	if available {
		status = 1.0
	}

	dragonflyAvailability.WithLabelValues(labels...).Set(status)
	dragonflyLatency.WithLabelValues(labels...).Observe(latency.Seconds())
}

// updateHealthStatus reports status to an external health checker when configured.
func updateHealthStatus(cfg *Config, available bool) {
	if cfg.health.checker != nil {
		name := cfg.health.name
		if name == "" {
			name = defaultName
		}
		cfg.health.checker.SetStatus(name, available)
	}
}

// logError logs connection issues with throttling to avoid log spam.
func logError(address string, count int) {
	switch {
	case count == 1:
		slog.Warn("DragonflyDB connection issues",
			"address", address,
			"consecutive_errors", count)
	case count >= maxConsecutiveErrors && count%maxConsecutiveErrors == 0:
		slog.Error("DragonflyDB persistent connection issues",
			"address", address,
			"consecutive_errors", count)
	}
}

// handlePanic recovers panics inside background goroutines.
func handlePanic(source string) {
	if r := recover(); r != nil {
		slog.Error("Recovered from panic in DragonflyDB goroutine",
			"source", source,
			"panic", r)
	}
}
