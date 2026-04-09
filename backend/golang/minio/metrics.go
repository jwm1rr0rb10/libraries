package minio

import (
	"context"
	"time"

	"github.com/jwm1rr0rb10/libraries/backend/golang/metrics"
)

const minioHealthCheckDuration = 5 * time.Second

var (
	// minioAvailability tracks whether the MinIO service is reachable.
	// Value is 1 when available, 0 when unavailable.
	minioAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "minio_availability",
			Help: "Indicates the availability of MinIO service (1 for available, 0 for unavailable)",
		},
		[]string{"endpoint"},
	)
)

// checkMinioAvailability starts a background goroutine that periodically checks
// MinIO health and updates Prometheus-style metrics and an optional external HealthChecker.
func checkMinioAvailability(ctx context.Context, client *Client, cfg *Config) error {
	cancelFn, healthErr := client.minioClient.HealthCheck(minioHealthCheckDuration)
	if healthErr != nil {
		return healthErr
	}

	// Set initial state to unavailable until the first successful check
	minioAvailability.WithLabelValues(cfg.endpoint).Set(0)

	go func() {
		ticker := time.NewTicker(cfg.health.intervalCheck)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				minioAvailability.WithLabelValues(cfg.endpoint).Set(0)
				cancelFn()
				return

			case <-ticker.C:
				// Perform a lightweight health check
				_, _ = client.minioClient.BucketExists(ctx, "healthcheck")

				if !client.minioClient.IsOffline() {
					minioAvailability.WithLabelValues(cfg.endpoint).Set(1)

					if cfg.health.checker != nil {
						cfg.health.checker.SetStatus(cfg.health.name, true)
					}
				} else {
					minioAvailability.WithLabelValues(cfg.endpoint).Set(0)

					if cfg.health.checker != nil {
						cfg.health.checker.SetStatus(cfg.health.name, false)
					}
				}
			}
		}
	}()

	return nil
}
