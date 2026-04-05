//go:build integration
// +build integration

package wsmanager

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

const serverURL = "ws://localhost:30100/ws/sfs" // Replace with your server address

// Connect to the server
func connectToServer(t *testing.T) net.Conn {
	conn, _, _, err := ws.DefaultDialer.Dial(context.Background(), serverURL)
	if err != nil {
		t.Fatalf("Failed to establish WebSocket connection: %v", err)
	}
	return conn
}

func TestFunctional(t *testing.T) {
	conn := connectToServer(t)
	defer conn.Close()

	// Send a message to the server
	message := []byte("Functional test!")
	err := wsutil.WriteClientMessage(conn, ws.OpText, message)
	if err != nil {
		t.Fatalf("Failed to write message to WebSocket: %v", err)
	}

	// Expecting some response from the server for functional test
	received, _, err := wsutil.ReadServerData(conn)
	if err != nil {
		t.Fatalf("Failed to read from WebSocket: %v", err)
	}
	t.Logf("Received message: %v", string(received))
}

func TestLoad(t *testing.T) {
	const clientCount = 100

	for i := 0; i < clientCount; i++ {
		go func() {
			conn := connectToServer(t)
			defer conn.Close()

			// Simulate some load by sending a message
			message := []byte("Load test!")
			err := wsutil.WriteClientMessage(conn, ws.OpText, message)
			if err != nil {
				t.Logf("Failed to write message to WebSocket: %v", err)
				return
			}
		}()
	}

	// Give the goroutines some time to execute. In a real-world scenario, use sync.WaitGroup or other synchronization mechanisms.
	time.Sleep(5 * time.Second)
}

func TestDisconnect(t *testing.T) {
	conn := connectToServer(t)

	// Send a message
	message := []byte("Before disconnect!")
	err := wsutil.WriteClientMessage(conn, ws.OpText, message)
	if err != nil {
		t.Fatalf("Failed to write message to WebSocket: %v", err)
	}

	// Disconnect
	conn.Close()

	// Try sending another message to check if we are really disconnected
	err = wsutil.WriteClientMessage(conn, ws.OpText, message)
	if err == nil {
		t.Fatalf("Should not be able to write after disconnecting")
	}
}

// Add other tests as needed...

func TestOtherTests(t *testing.T) {
	// Implement other specific tests here...
}
