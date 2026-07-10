package nats

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jwm1rr0rb10/libraries/backend/golang/logging"
	"github.com/jwm1rr0rb10/libraries/backend/golang/tracing"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// PublishAsync publishes a message asynchronously using JetStream and waits for the ACK.
func (c *Client) PublishAsync(ctx context.Context, subject string, data []byte, opts ...PublishOption) (err error) {
	if c.Config.tracing {
		var span trace.Span
		ctx, span = tracing.Continue(ctx, "PublishAsync")
		defer span.End()

		tracing.TraceValue(ctx, "subject", subject)
		tracing.TraceAny(ctx, "data", data)
	}

	msg := nats.NewMsg(subject)
	msg.Data = data

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(msg.Header))

	ack, err := c.js.PublishMsgAsync(msg, opts...)
	if err != nil {
		return fmt.Errorf("PublishAsync: %w", err)
	}

	select {
	case <-ack.Ok():
		return nil
	case ackErr := <-ack.Err():
		return fmt.Errorf("PublishAsync: %w", ackErr)
	}
}

// SubscribeAsync registers an asynchronous consumer using QueueSubscribe.
// The handler is executed in the NATS callback thread.
// It automatically handles message acknowledgement (Ack/Nak) based on the handler's return value.
func (c *Client) SubscribeAsync(
	ctx context.Context,
	subject, consumerID string,
	handler SubscribeHandler,
	opts ...SubscribeOption,
) (err error) {
	if consumerID == "" {
		consumerID = c.Config.consumerID
	}

	_, err = c.js.QueueSubscribe(subject, consumerID, func(msg *nats.Msg) {
		var hErr error

		if msg.Header == nil {
			msg.Header = make(nats.Header)
		}

		// Extract tracing context from message headers
		traceCtx := otel.GetTextMapPropagator().
			Extract(context.Background(), propagation.HeaderCarrier(msg.Header))

		mdTimestamp, mdConsumer := metricsMetadata(msg)

		ObserveDeliveryTimeMs(msg.Subject, mdConsumer, mdTimestamp, true)
		observer := ObserveProcessingTimeMs(msg.Subject, consumerID, true)

		// Mark message as InProgress (for JetStream redelivery control)
		if hErr = msg.InProgress(); hErr != nil {
			slog.With("error", hErr.Error()).Error("failed to set message in progress")
			return
		}

		hErr = handler(traceCtx, msg)
		observer(&hErr)

		if hErr != nil {
			logging.WithAttrs(
				traceCtx,
				logging.ErrAttr(hErr),
				logging.StringAttr("data", string(msg.Data)),
				logging.StringAttr("subject", msg.Subject),
				logging.AnyAttr("header", msg.Header),
			).Error("subscribe async handle error")

			// Автоматический Nak при ошибке хендлера
			if nakErr := msg.Nak(); nakErr != nil {
				slog.With("error", nakErr.Error()).Error("SubscribeAsync: failed to Nak message")
			}
			return
		}

		// Автоматический Ack при успехе
		if ackErr := msg.Ack(); ackErr != nil {
			slog.With("error", ackErr.Error()).Error("SubscribeAsync: failed to Ack message")
		}
	}, opts...)
	if err != nil {
		return fmt.Errorf("SubscribeAsync: %w", err)
	}

	return nil
}
