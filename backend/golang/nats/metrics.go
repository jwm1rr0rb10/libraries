package nats

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jwm1rr0rb10/libraries/backend/golang/metrics"
	"github.com/nats-io/nats.go"
)

type ObserveWithErr func(err *error)

var (
	deliveryBuckets       = []float64{1, 10, 25, 50, 100, 150, 200, 500, 1000, 2500, 5000, 10000, 20000, 30000}
	processMessageBuckets = []float64{1, 10, 25, 50, 100, 150, 200, 500, 1000, 2500, 5000, 10000, 20000, 30000}
)

var (
	deliveryTimeMs = metrics.NewHistogramVec(
		metrics.HistogramOpts{
			Name:    "nats_stream_delivery_time_ms",
			Help:    "The time for message delivery from NATS (milliseconds)",
			Buckets: deliveryBuckets,
		},
		[]string{"subject", "consumer_id", "is_async"},
	)

	messageProcessingTimeMs = metrics.NewHistogramVec(
		metrics.HistogramOpts{
			Name:    "nats_stream_message_processing_time_ms",
			Help:    "The time that consumer process message from consume till ack (milliseconds)",
			Buckets: processMessageBuckets,
		},
		[]string{"subject", "consumer_id", "is_async", "is_err"},
	)

	natsAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "nats_availability",
			Help: "Indicates the availability of NATS connection (1 for connected, 0 for disconnected)",
		},
		[]string{"endpoint", "consumer_id"},
	)
)

func ObserveDeliveryTimeMs(subject, consumerID string, ts time.Time, isAsync bool) {
	deliveryTimeMs.
		WithLabelValues(subject, consumerID, strconv.FormatBool(isAsync)).
		Observe(float64(time.Since(ts).Milliseconds()))
}

func ObserveProcessingTimeMs(subject, consumerID string, isAsync bool) ObserveWithErr {
	ts := time.Now()

	return func(err *error) {
		var isErr bool
		if err != nil && *err != nil {
			isErr = true
		}

		messageProcessingTimeMs.WithLabelValues(
			subject,
			consumerID,
			strconv.FormatBool(isAsync),
			strconv.FormatBool(isErr),
		).Observe(float64(time.Since(ts).Milliseconds()))
	}
}

func metricsMetadata(msg *Msg) (time.Time, string) {
	metadata, err := msg.Metadata()
	if err != nil {
		return time.Time{}, ""
	}
	return metadata.Timestamp, metadata.Consumer
}

func labelsFor(cfg *Config) []string {
	return []string{strings.Join(cfg.servers, ","), cfg.consumerID}
}

func markConnected(cfg *Config, client *nats.Conn) {
	updateAvailability(cfg, client.IsConnected())
}

func startHealthCheck(ctx context.Context, client *nats.Conn, cfg *Config) {
	go func() {
		ticker := time.NewTicker(cfg.HealthCheckInterval())
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				updateAvailability(cfg, client.IsConnected())

			case <-ctx.Done():
				natsAvailability.WithLabelValues(labelsFor(cfg)...).Set(0)
				return
			}
		}
	}()
}

func updateAvailability(cfg *Config, connected bool) {
	labels := labelsFor(cfg)
	if connected {
		natsAvailability.WithLabelValues(labels...).Set(1)
		if cfg.health.checker != nil {
			cfg.health.checker.SetStatus(cfg.health.name, true)
		}
		return
	}

	natsAvailability.WithLabelValues(labels...).Set(0)
	if cfg.health.checker != nil {
		cfg.health.checker.SetStatus(cfg.health.name, false)
	}
}
