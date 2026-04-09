package redis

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
	redisAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "redis_availability",
			Help: "Redis connection availability (1 - available, 0 - unavailable)",
		},
		[]string{"address", "db"},
	)

	redisLatency = metrics.NewHistogramVec(
		metrics.HistogramOpts{
			Name:    "redis_ping_latency_seconds",
			Help:    "Redis ping latency distribution",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5},
		},
		[]string{"address", "db"},
	)
)

// startHealthCheck запускает периодические health-check'и Redis в отдельной горутине.
// Важно: весь код внутри go func() — чтобы NewClient не блокировался.
func startHealthCheck(ctx context.Context, client *Client, cfg *Config) {
	labels := []string{cfg.address, strconv.Itoa(cfg.db)}
	consecutiveErrors := 0

	// Инициализируем метрики как "недоступно" до первого успешного пинга
	redisAvailability.WithLabelValues(labels...).Set(0)

	go func() {
		defer handlePanic("health check goroutine")

		// Неблокирующая задержка перед первым чекoм (было снаружи — это блокировало NewClient)
		time.Sleep(2 * time.Second)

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
				slog.Info("Stopping Redis health checks", "address", cfg.address)
				return
			}
		}
	}()
}

// checkConnection выполняет Ping с жёстким таймаутом.
func checkConnection(ctx context.Context, client *Client) (bool, time.Duration) {
	start := time.Now()

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err := client.Ping(pingCtx).Err()
	return err == nil, time.Since(start)
}

// updateMetrics обновляет Prometheus-метрики (доступность + гистограмма latency).
func updateMetrics(labels []string, available bool, latency time.Duration) {
	status := 0.0
	if available {
		status = 1.0
	}

	redisAvailability.WithLabelValues(labels...).Set(status)
	redisLatency.WithLabelValues(labels...).Observe(latency.Seconds())
}

// updateHealthStatus передаёт статус во внешний health-checker (если настроен).
func updateHealthStatus(cfg *Config, available bool) {
	if cfg.health.checker != nil {
		name := cfg.health.name
		if name == "" {
			name = defaultName
		}
		cfg.health.checker.SetStatus(name, available)
	}
}

// logError — простое троттлинговое логирование ошибок, чтобы не спамило.
func logError(address string, count int) {
	switch {
	case count >= maxConsecutiveErrors:
		slog.Error("Redis persistent connection issues",
			"address", address,
			"consecutive_errors", count)
	case count%maxConsecutiveErrors == 0:
		slog.Warn("Redis connection issues",
			"address", address,
			"attempts", count)
	}
}

// handlePanic восстанавливает паники внутри health-check горутины.
func handlePanic(source string) {
	if r := recover(); r != nil {
		slog.Error("Recovered from panic in Redis goroutine",
			"source", source,
			"panic", r)
	}
}
