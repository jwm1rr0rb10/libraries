package nats

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	natstest "github.com/nats-io/nats-server/v2/test"
)

func runNATSServer(t *testing.T) string {
	t.Helper()

	opts := &server.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		JetStream: true,
	}
	srv := natstest.RunServer(opts)
	t.Cleanup(srv.Shutdown)
	return srv.ClientURL()
}

func TestNewClientValidation(t *testing.T) {
	_, err := NewClient(context.Background(), nil)
	if !errors.Is(err, ErrNilConfig) {
		t.Fatalf("expected ErrNilConfig, got %v", err)
	}

	_, err = NewClient(context.Background(), NewConfig(nil, "consumer"))
	if !errors.Is(err, ErrEmptyServers) {
		t.Fatalf("expected ErrEmptyServers, got %v", err)
	}
}

func TestCreateStreamValidation(t *testing.T) {
	client := &Client{js: nil}

	if err := client.CreateStream(""); !errors.Is(err, ErrEmptyStreamName) {
		t.Fatalf("expected ErrEmptyStreamName, got %v", err)
	}

	if err := client.CreateStream("orders"); !errors.Is(err, ErrEmptySubjects) {
		t.Fatalf("expected ErrEmptySubjects, got %v", err)
	}
}

func TestClientLifecycle(t *testing.T) {
	url := runNATSServer(t)
	checker := &mockHealthChecker{}

	cfg := NewConfig([]string{url}, "test-consumer",
		WithHealthChecker("nats", checker),
		WithIntervalCheck(20*time.Millisecond),
	)

	connectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	client, err := NewClient(connectCtx, cfg)
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if !client.nc.IsConnected() {
		t.Fatal("expected connected client")
	}

	time.Sleep(60 * time.Millisecond)
	if checker.calls == 0 {
		t.Fatal("expected health checker updates")
	}
	if !checker.status {
		t.Fatal("expected healthy status")
	}
}

func TestCreateStreamAndPublish(t *testing.T) {
	url := runNATSServer(t)

	cfg := NewConfig([]string{url}, "test-consumer")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := NewClient(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	stream := "orders"
	subject := "created"

	if err := client.CreateStream(stream, WithSubjects(subject)); err != nil {
		t.Fatal(err)
	}

	payload := []byte("hello")
	if err := client.PublishSync(ctx, stream+"."+subject, payload); err != nil {
		t.Fatal(err)
	}

	messages, err := client.Fetch(stream+"."+subject, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 || string(messages[0].Data) != string(payload) {
		t.Fatalf("unexpected messages: %+v", messages)
	}
}

func TestMessageAttributes(t *testing.T) {
	attrs := MessageAttributes(&Msg{
		Subject: "orders.created",
		Data:    []byte("payload"),
		Reply:   "reply.subject",
	})

	if len(attrs) < 3 {
		t.Fatalf("expected attributes, got %d", len(attrs))
	}
}
