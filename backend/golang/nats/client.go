package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hashicorp/go-multierror"
	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/attribute"
)

type Client struct {
	Config *Config
	nc     *nats.Conn
	js     nats.JetStreamContext
}

// NewClient creates a fully initialized NATS JetStream client and starts background health monitoring.
func NewClient(ctx context.Context, config *Config) (*Client, error) {
	options := nats.GetDefaultOptions()
	options.Servers = config.servers

	if config.token != "" {
		options.Token = config.token
	} else if config.username != "" && config.password != "" {
		options.User = config.username
		options.Password = config.password
	}

	// Attach debug handlers if requested
	setDebugHandlers(&options, config.debug)

	nc, err := options.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	// Start background availability monitoring
	checkNatsAvailability(ctx, nc, config)

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	return &Client{
		Config: config,
		nc:     nc,
		js:     js,
	}, nil
}

// Fetch pulls a limited number of messages from a stream using PullSubscribe.
// The subscription is automatically cleaned up after fetching.
func (c *Client) Fetch(subject, consumerID string, limit int, opts ...SubscribeOption) (_ []*nats.Msg, err error) {
	if consumerID == "" {
		consumerID = c.Config.consumerID
	}

	sub, err := c.js.PullSubscribe(subject, consumerID, opts...)
	if err != nil {
		return nil, errors.Wrap(err, "pull subscribe")
	}

	defer func() {
		if unsErr := sub.Unsubscribe(); unsErr != nil {
			err = multierror.Append(err, unsErr)
		}
	}()

	messages, err := sub.Fetch(limit)
	if err != nil {
		return nil, errors.Wrap(err, "fetch messages")
	}

	return messages, nil
}

// PullSubscribe creates a pull-based subscription (consumer) on a stream.
func (c *Client) PullSubscribe(subject, consumerID string, opts ...SubscribeOption) (*Subscription, error) {
	if consumerID == "" {
		consumerID = c.Config.consumerID
	}

	sub, err := c.js.PullSubscribe(subject, consumerID, opts...)
	if err != nil {
		return nil, errors.Wrap(err, "pull subscribe")
	}

	return sub, nil
}

// Close gracefully shuts down the NATS connection and waits for pending async publishes to complete.
func (c *Client) Close() error {
	// Wait for all async publishes to finish
	<-c.js.PublishAsyncComplete()

	if err := c.nc.Flush(); err != nil {
		return errors.Wrap(err, "nc.Flush")
	}

	if !c.nc.IsClosed() {
		c.nc.Close()
	}

	return nil
}

// MessageAttributes returns OpenTelemetry attributes useful for tracing a NATS message.
func MessageAttributes(msg *nats.Msg) []attribute.KeyValue {
	var header, meta attribute.KeyValue

	// Marshal header (non-critical, ignore errors)
	if hd, err := json.Marshal(msg.Header); err == nil {
		header = attribute.Key("nats.message.header").String(string(hd))
	}

	// Marshal metadata if available
	if metadata, err := msg.Metadata(); err == nil {
		if md, jsonErr := json.Marshal(metadata); jsonErr == nil {
			meta = attribute.Key("nats.message.metadata").String(string(md))
		}
	}

	return []attribute.KeyValue{
		attribute.Key("subject").String(msg.Subject),
		attribute.Key("data").String(string(msg.Data)),
		attribute.Key("reply").String(msg.Reply),
		header,
		meta,
	}
}

// logDebugNatsConnection logs detailed connection information for debugging.
func logDebugNatsConnection(c *nats.Conn, msg string) {
	if c == nil || !c.IsConnected() || c.IsClosed() || c.Status() == nats.CLOSED {
		slog.Error("no active nats connection")
		return
	}

	log := slog.With(
		slog.String("status", c.Status().String()),
		slog.Uint64("stats.reconnects", c.Stats().Reconnects),
		slog.Uint64("stats.in_messages", c.Stats().InMsgs),
		slog.Uint64("stats.out_messages", c.Stats().OutMsgs),
		slog.Uint64("stats.in_bytes", c.Stats().InBytes),
		slog.Uint64("stats.out_bytes", c.Stats().OutBytes),
	)

	if lastErr := c.LastError(); lastErr != nil {
		log = log.With(slog.String("error", lastErr.Error()))
	}

	log.Info(msg)
}

// setDebugHandlers attaches debug callbacks to the NATS options when debug mode is enabled.
func setDebugHandlers(options *nats.Options, debug bool) {
	if options == nil {
		slog.Error("no nats options provided")
		return
	}

	if !debug {
		return
	}

	options.ClosedCB = func(c *nats.Conn) {
		logDebugNatsConnection(c, "NATS closed callback")
	}
	options.ReconnectedCB = func(c *nats.Conn) {
		logDebugNatsConnection(c, "NATS reconnected callback")
	}
	options.DisconnectedErrCB = func(c *nats.Conn, err error) {
		logDebugNatsConnection(c, "NATS disconnected callback")
		if err != nil {
			slog.With("error", err.Error()).Info("NATS disconnected with error")
		}
	}
	options.AsyncErrorCB = func(c *nats.Conn, subscription *nats.Subscription, err error) {
		logDebugNatsConnection(c, "NATS async error callback")
		if err != nil && subscription != nil {
			slog.With("error", err.Error(), "subject", subscription.Subject).
				Info("async error in subscription")
		}
	}
}
