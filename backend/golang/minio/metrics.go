package minio

import (
	"context"
	"time"

	"github.com/jwm1rr0rb10/libraries/backend/golang/metrics"
)

const minioHealthCheckDuration = 5 * time.Second

var (
	minioAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "minio_availability",
			Help: "Indicates the availability of MinIO service (1 for available, 0 for unavailable)",
		},
		[]string{"endpoint"},
	)
)

func (c *Client) startHealthCheck(ctx context.Context, cfg *Config) error {
	healthStop, err := c.minioClient.HealthCheck(minioHealthCheckDuration)
	if err != nil {
		return err
	}
	c.healthStop = healthStop

	markAvailable(cfg, c.minioClient.IsOffline())

	healthCtx, healthCancel := context.WithCancel(context.Background())
	c.healthCancel = healthCancel

	go func() {
		ticker := time.NewTicker(cfg.HealthCheckInterval())
		defer ticker.Stop()

		for {
			select {
			case <-healthCtx.Done():
				minioAvailability.WithLabelValues(cfg.endpoint).Set(0)
				return

			case <-ticker.C:
				checkCtx, cancel := context.WithTimeout(healthCtx, minioHealthCheckDuration)
				_, _ = c.minioClient.BucketExists(checkCtx, "healthcheck")
				cancel()

				markAvailable(cfg, c.minioClient.IsOffline())
			}
		}
	}()

	return nil
}

func markAvailable(cfg *Config, offline bool) {
	if offline {
		minioAvailability.WithLabelValues(cfg.endpoint).Set(0)
		if cfg.health.checker != nil {
			cfg.health.checker.SetStatus(cfg.health.name, false)
		}
		return
	}

	minioAvailability.WithLabelValues(cfg.endpoint).Set(1)
	if cfg.health.checker != nil {
		cfg.health.checker.SetStatus(cfg.health.name, true)
	}
}
