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
	// deliveryBuckets defines histogram buckets for message delivery latency (milliseconds).
	deliveryBuckets = []float64{1, 10, 25, 50, 100, 150, 200, 500, 1000, 2500, 5000, 10000, 20000, 30000}

	// processMessageBuckets defines histogram buckets for message processing time (milliseconds).
	processMessageBuckets = []float64{1, 10, 25, 50, 100, 150, 200, 500, 1000, 2500, 5000, 10000, 20000, 30000}
)

var (
	// deliveryTimeMs records how long it took for a message to be delivered from the NATS server to the consumer.
	deliveryTimeMs = metrics.NewHistogramVec(
		metrics.HistogramOpts{
			Name:    "nats_stream_delivery_time_ms",
			Help:    "The time for message delivery from NATS (milliseconds)",
			Buckets: deliveryBuckets,
		},
		[]string{"subject", "consumer_id", "is_async"},
	)

	// messageProcessingTimeMs records how long the application took to process a message (from receive to ACK).
	messageProcessingTimeMs = metrics.NewHistogramVec(
		metrics.HistogramOpts{
			Name:    "nats_stream_message_processing_time_ms",
			Help:    "The time that consumer process message from consume till ack (milliseconds)",
			Buckets: processMessageBuckets,
		},
		[]string{"subject", "consumer_id", "is_async", "is_err"},
	)

	// natsAvailability tracks whether the NATS connection is healthy (1 = connected, 0 = disconnected).
	natsAvailability = metrics.NewGaugeVec(
		metrics.GaugeOpts{
			Name: "nats_availability",
			Help: "Indicates the availability of NATS connection (1 for connected, 0 for disconnected)",
		},
		[]string{"endpoint", "consumer_id"},
	)
)

// ObserveDeliveryTimeMs records delivery latency for a message.
func ObserveDeliveryTimeMs(subject, consumerID string, ts time.Time, isAsync bool) {
	deliveryTimeMs.
		WithLabelValues(subject, consumerID, strconv.FormatBool(isAsync)).
		Observe(float64(time.Since(ts).Milliseconds()))
}

// ObserveProcessingTimeMs returns a callback that records processing time once the handler finishes.
func ObserveProcessingTimeMs(subject, consumerID string, isAsync bool) ObserveWithErr {
	ts := time.Now()

	return func(err *error) {
		var isErr bool
		if err != nil && *err != nil {
			isErr = true
		}

		observer := messageProcessingTimeMs.WithLabelValues(
			subject,
			consumerID,
			strconv.FormatBool(isAsync),
			strconv.FormatBool(isErr),
		)
		observer.Observe(float64(time.Since(ts).Milliseconds()))
	}
}

// metricsMetadata extracts timestamp and consumer ID from a NATS message metadata.
func metricsMetadata(msg *Msg) (time.Time, string) {
	metadata, err := msg.Metadata()
	if err != nil {
		return time.Time{}, ""
	}
	return metadata.Timestamp, metadata.Consumer
}

// checkNatsAvailability starts a background goroutine that periodically updates
// the availability metric and notifies an optional external HealthChecker.
func checkNatsAvailability(ctx context.Context, client *nats.Conn, cfg *Config) {
	dsn := strings.Join(cfg.servers, ",")

	natsAvailability.WithLabelValues(dsn, cfg.consumerID).Set(0)

	go func() {
		ticker := time.NewTicker(cfg.health.intervalCheck)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if client.IsConnected() {
					natsAvailability.WithLabelValues(dsn, cfg.consumerID).Set(1)

					if cfg.health.checker != nil {
						cfg.health.checker.SetStatus(cfg.health.name, true)
					}
				} else {
					natsAvailability.WithLabelValues(dsn, cfg.consumerID).Set(0)

					if cfg.health.checker != nil {
						cfg.health.checker.SetStatus(cfg.health.name, false)
					}
				}

			case <-ctx.Done():
				return
			}
		}
	}()
}
