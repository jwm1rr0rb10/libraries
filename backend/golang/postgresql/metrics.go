package psql

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/metrics"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// postgresAvailability tracks connection health status.
	postgresAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "postgres_availability",
			Help: "PostgreSQL connection status (1=healthy, 0=unhealthy)",
		},
		[]string{"host", "database"},
	)
)

// checkPostgresAvailability starts background health checks with exponential
// backoff and exposes Prometheus-style metrics.
func checkPostgresAvailability(ctx context.Context, pool *pgxpool.Pool, cfg *Config) error {
	u, err := url.Parse(cfg.dsn)
	if err != nil {
		return fmt.Errorf("dsn parse error: %w", err)
	}

	host := u.Hostname()
	database := strings.TrimPrefix(u.Path, "/")

	// Initialize metric with unhealthy state
	postgresAvailability.WithLabelValues(host, database).Set(0)

	go func() {
		retryDelay := time.Second
		const maxRetryDelay = 30 * time.Second

		for {
			select {
			case <-ctx.Done():
				return
			default:
				if err := pool.Ping(ctx); err != nil {
					log.Printf("PostgreSQL ping failed (retry in %v): %v", retryDelay, err)
					postgresAvailability.WithLabelValues(host, database).Set(0)
					retryDelay = minDuration(retryDelay*2, maxRetryDelay)
				} else {
					postgresAvailability.WithLabelValues(host, database).Set(1)
					retryDelay = time.Second // Reset delay on success
				}
				time.Sleep(retryDelay)
			}
		}
	}()

	return nil
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
