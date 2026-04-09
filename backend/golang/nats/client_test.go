package nats

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// This file contains basic smoke tests for the NATS client.
// For full integration tests you should run a local NATS server (docker-compose or testcontainers).

func TestClient_NewClient(t *testing.T) {
	// Minimal config for unit test (real tests would use a running NATS server)
	cfg := NewConfig([]string{"nats://localhost:4222"}, "test-consumer")
	_, err := NewClient(context.Background(), cfg)
	// We expect connection error in pure unit test environment
	assert.Error(t, err)
}

func TestClient_CreateStream(t *testing.T) {
	// This is a unit test that only validates option application and validation logic.
	// Real stream creation requires a running NATS JetStream server.
	client := &Client{} // mock for validation test

	err := client.CreateStream("")
	assert.Error(t, err)

	err = client.CreateStream("test-stream")
	assert.Error(t, err) // missing subjects
}
