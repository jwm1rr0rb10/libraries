package nats

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
	"github.com/jwm1rr0rb10/libraries/backend/golang/tracing"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// PublishSync publishes a message synchronously using JetStream.
func (c *Client) PublishSync(ctx context.Context, subject string, data []byte, opts ...PublishOption) (err error) {
	if c.Config.tracing {
		var span trace.Span
		ctx, span = tracing.Start(ctx, "PublishSync")
		defer span.End()

		tracing.TraceValue(ctx, "subject", subject)
		tracing.TraceAny(ctx, "data", data)
	}

	msg := nats.NewMsg(subject)
	msg.Data = data

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(msg.Header))

	_, err = c.js.PublishMsg(msg, opts...)
	if err != nil {
		return fmt.Errorf("PublishSync: %w", err)
	}

	return nil
}

// SubscribeSync starts a synchronous blocking consumer loop.
// It blocks on NextMsgWithContext and respects the provided context for graceful shutdown.
// It automatically handles message acknowledgement (Ack/Nak) and does not terminate the loop on handler errors.
func (c *Client) SubscribeSync(
	ctx context.Context,
	subject, consumerID string,
	handler SubscribeHandler,
	opts ...SubscribeOption,
) error {
	if consumerID == "" {
		consumerID = c.Config.consumerID
	}

	sub, err := c.js.QueueSubscribeSync(subject, consumerID, opts...)
	if err != nil {
		return fmt.Errorf("SubscribeSync: %w", err)
	}

	for {
		msg, nextMsgErr := sub.NextMsgWithContext(ctx)
		if nextMsgErr != nil {
			if ctx.Err() != nil {
				return nil // Graceful shutdown requested via context
			}
			// Пропускаем таймаут (если очередь пуста, просто продолжаем ждать)
			if errors.Is(nextMsgErr, nats.ErrTimeout) {
				continue
			}
			return errors.Wrap(nextMsgErr, "NextMsgWithContext")
		}

		if msg.Header == nil {
			msg.Header = make(nats.Header)
		}

		// Извлекаем родительский контекст ДО создания спана!
		extractedCtx := otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(msg.Header))

		var span trace.Span
		// Стартуем спан от извлеченного контекста
		extractedCtx, span = tracing.Start(extractedCtx, "SubscribeSync")
		span.SetAttributes(MessageAttributes(msg)...)

		mdTimestamp, mdConsumer := metricsMetadata(msg)

		ObserveDeliveryTimeMs(msg.Subject, mdConsumer, mdTimestamp, false)
		observer := ObserveProcessingTimeMs(msg.Subject, consumerID, false)

		err = handler(extractedCtx, msg)
		observer(&err)

		if err != nil {
			// НЕ завершаем работу консьюмера при ошибке бизнес-логики!
			slog.With("error", err.Error(), "subject", msg.Subject).Error("SubscribeSync: handler execution failed")

			// Автоматический Nak (redelivery)
			if nakErr := msg.Nak(); nakErr != nil {
				slog.With("error", nakErr.Error()).Error("SubscribeSync: failed to Nak message")
			}

			span.RecordError(err)
			span.End()
			continue
		}

		// Автоматический Ack при успехе
		if ackErr := msg.Ack(); ackErr != nil {
			slog.With("error", ackErr.Error()).Error("SubscribeSync: failed to Ack message")
		}

		span.End()
	}
}
