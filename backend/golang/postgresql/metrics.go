package psql

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jwm1rr0rb10/libraries/backend/golang/metrics"
)

var (
	postgresAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "postgres_availability",
			Help: "PostgreSQL connection status (1=healthy, 0=unhealthy)",
		},
		[]string{"host", "database"},
	)
)

func parseDSNLabels(dsn string) (host, database string, err error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", "", fmt.Errorf("dsn parse error: %w", err)
	}
	return u.Hostname(), strings.TrimPrefix(u.Path, "/"), nil
}

func markPostgresAvailable(cfg *Config, available bool) {
	host, database, err := parseDSNLabels(cfg.dsn)
	if err != nil {
		return
	}

	if available {
		postgresAvailability.WithLabelValues(host, database).Set(1)
		return
	}
	postgresAvailability.WithLabelValues(host, database).Set(0)
}

func startPostgresAvailabilityCheck(ctx context.Context, pool *pgxpool.Pool, cfg *Config) error {
	host, database, err := parseDSNLabels(cfg.dsn)
	if err != nil {
		return err
	}

	go func() {
		ticker := time.NewTicker(cfg.HealthCheckInterval())
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				postgresAvailability.WithLabelValues(host, database).Set(0)
				return

			case <-ticker.C:
				pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
				err := pool.Ping(pingCtx)
				cancel()

				if err != nil {
					postgresAvailability.WithLabelValues(host, database).Set(0)
				} else {
					postgresAvailability.WithLabelValues(host, database).Set(1)
				}
			}
		}
	}()

	return nil
}
