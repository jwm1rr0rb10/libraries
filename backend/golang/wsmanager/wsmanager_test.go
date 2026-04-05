package wsmanager

import (
	"context"
	"log"
	"net"
	"sync"
	"testing"
	"time"

	"git.adapticode.com/libraries/golang/core/rnd"
	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"
	"github.com/vmihailenco/msgpack"
)

type WebsocketMessageData struct {
	_msgpack struct{} `msgpack:",as_array"` //nolint:unused

	Test string
}

func setupWsTestServer(sm *SessionManager) net.Listener {
	ln, _ := net.Listen("tcp", "localhost:30100")

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			_, err = ws.Upgrade(conn)
			if err != nil {
				conn.Close()
				continue
			}

			sm.Register(conn)
		}
	}()

	return ln
}

func dial(ln net.Listener) (net.Conn, error) {
	conn, _, _, err := ws.DefaultDialer.Dial(context.Background(), "ws://"+ln.Addr().String()+"/ws/sfs")
	if err != nil {
		return nil, errors.Wrap(err, "Failed to connect")
	}

	return conn, nil
}

func readBytes(data []byte) (*WebsocketMessageData, error) {
	gotmsg := new(WebsocketMessageData)
	err := msgpack.Unmarshal(data, &gotmsg)
	if err != nil {
		return nil, errors.Wrap(err, "Failed to unmarshal message")
	}

	return gotmsg, nil
}

func prepareMessage() (*WebsocketMessageData, []byte, error) {
	msg := &WebsocketMessageData{Test: rnd.RandomString(rnd.RandInt(1, 100))}

	msgBytes, marshErr := msgpack.Marshal(msg)
	if marshErr != nil {
		return nil, nil, errors.Wrap(marshErr, "Error convert answer message to byte")
	}

	return msg, msgBytes, nil
}

func writeClientMessage(conn net.Conn) (*WebsocketMessageData, []byte, error) {
	msg, msgBytes, err := prepareMessage()
	if err != nil {
		return nil, nil, errors.Wrap(err, "Error prepare message")
	}

	err = wsutil.WriteClientMessage(conn, ws.OpBinary, msgBytes)
	if err != nil {
		return nil, nil, errors.Wrap(err, "Error write client message")
	}

	return msg, msgBytes, nil
}

func TestConnectionRegistrationAndMessageReceive(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	// Connect as a client
	conn, err := dial(ln)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	// Send a message
	sentMessage, _, err := writeClientMessage(conn)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	select {
	case data := <-sm.DataChannel():
		gotmsg, err := readBytes(data.Message)
		if err != nil {
			t.Fatalf("Failed to unmarhsal message: %v", err)
		}

		if sentMessage.Test != gotmsg.Test {
			t.Fatalf("Expected message '%s', got '%s'", sentMessage.Test, gotmsg.Test)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("Timed out waiting for message")
	}
}

func TestSendToClient(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	// Connect as a client
	conn, err := dial(ln)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	// Send a message to ensure registration
	_, sentBytes, err := writeClientMessage(conn)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	err = wsutil.WriteClientMessage(conn, ws.OpBinary, sentBytes)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	<-sm.DataChannel() // Ensure registration by consuming the initial message

	sentMsg, replyBytes, err := prepareMessage()
	if err != nil {
		t.Fatalf("Failed to prepare message: %v", err)
	}

	sm.Broadcast(replyBytes, DataTypeBinary)

	msg, _, err := wsutil.ReadServerData(conn)
	if err != nil {
		t.Fatalf("Failed to read server message: %v", err)
	}

	gotmsg, err := readBytes(msg)
	if err != nil {
		t.Fatalf("Failed to unmarhsal message: %v", err)
	}

	if gotmsg.Test != sentMsg.Test {
		t.Fatalf("Expected message '%s', got '%s'", sentMsg.Test, gotmsg.Test)
	}
}

func TestBroadcastToMultipleClients(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	// Connect multiple clients
	clientCount := 3
	conns := make([]net.Conn, clientCount)
	for i := 0; i < clientCount; i++ {
		conn, err := dial(ln)
		if err != nil {
			t.Fatalf("Failed to connect: %v", err)
		}

		conns[i] = conn

		defer conn.Close()
	}

	// Broadcast a message
	broadcastMessage := []byte("Broadcast test!")
	sm.Broadcast(broadcastMessage, DataTypeText)

	// Check if all clients received the broadcasted message
	for i, conn := range conns {
		msg, _, err := wsutil.ReadServerData(conn)
		if err != nil || string(msg) != string(broadcastMessage) {
			t.Errorf("Client %d expected broadcast message '%s', but got '%s'", i, broadcastMessage, msg)
		}
	}
}

func TestStartPeriodicSender(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	// Connect as a client
	conn, err := dial(ln)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	defer conn.Close()

	// Start periodic sending
	sentMsg, replyBytes, err := prepareMessage()
	if err != nil {
		t.Fatalf("Failed to prepare message: %v", err)
	}

	sm.StartPeriodicSender(1*time.Second, replyBytes, DataTypeBinary)

	// Expect to receive periodic messages
	for i := 0; i < 3; i++ {
		msg, _, err := wsutil.ReadServerData(conn)
		if err != nil {
			t.Fatalf("Failed to read server message: %v", err)
		}

		gotmsg, err := readBytes(msg)
		if err != nil {
			t.Fatalf("Failed to unmarhsal message: %v", err)
		}

		if gotmsg.Test != sentMsg.Test {
			t.Fatalf("Expected message '%s', got '%s'", sentMsg.Test, gotmsg.Test)
		}

		time.Sleep(1 * time.Second) // Wait for the next message
	}
}

func TestBinaryMessageHandling(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	// Connect as a client
	conn, err := dial(ln)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	defer conn.Close()

	// Send a binary message
	sentMessage, _, err := writeClientMessage(conn)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	select {
	case data := <-sm.DataChannel():
		gotmsg, err := readBytes(data.Message)
		if err != nil {
			t.Fatalf("Failed to unmarhsal message: %v", err)
		}

		if sentMessage.Test != gotmsg.Test {
			t.Fatalf("Expected message '%s', got '%s'", sentMessage.Test, gotmsg.Test)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("Timed out waiting for message")
	}
}

func TestClientDisconnectionHandling(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	// Connect as a client
	conn, err := dial(ln)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	// Get the connection ID by sending an initial message and observing it
	_, _, err = writeClientMessage(conn)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	clientData := <-sm.DataChannel()
	connID := clientData.ConnectionID

	conn.Close() // Close client connection

	time.Sleep(1 * time.Second) // Allow time for server to handle disconnection

	// Try sending a message to the disconnected client
	_, sentBytes, err := prepareMessage()
	if err != nil {
		t.Fatalf("Failed to prepare message: %v", err)
	}

	err = sm.Unicast(connID, sentBytes, DataTypeBinary)
	if err != ErrNoSession {
		t.Errorf("Expected error '%v', got '%v'", ErrNoSession, err)
	}
}

const (
	clientCount        = 120 // number of clients to connect
	msgToSendPerClient = 100 // number of messages to send per client
	loadTestTimeout    = 10 * time.Second
)

func TestLoadConnectClients(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	var wg sync.WaitGroup

	log.Printf("Connecting %d clients...\n", clientCount)

	startTime := time.Now()

	for i := 0; i < clientCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			conn, err := dial(ln)
			if err != nil {
				t.Fatalf("Failed to connect: %v", err)
			}

			defer conn.Close()
			time.Sleep(300 * time.Millisecond)
		}()
	}

	wg.Wait()

	endTime := time.Now()
	log.Printf("Connected %d clients in %v\n", clientCount, endTime.Sub(startTime))

}

func TestLoadSendMessage(t *testing.T) {
	sm := NewSessionManager(1000, true)
	ln := setupWsTestServer(sm)
	defer ln.Close()

	var wg sync.WaitGroup

	// First, connect all the clients
	conns := make([]net.Conn, clientCount)
	for i := 0; i < clientCount; i++ {
		conn, err := dial(ln)
		if err != nil {
			t.Fatalf("Failed to connect: %v", err)
		}

		defer conn.Close()
		conns[i] = conn
	}

	log.Printf("Sending messages from %d clients...\n", clientCount)

	startTime := time.Now()

	for _, conn := range conns {
		wg.Add(1)

		go func(c net.Conn) {
			defer wg.Done()

			for j := 0; j < msgToSendPerClient; j++ {
				_, _, err := writeClientMessage(c)
				if err != nil {
					t.Fatalf("Failed to send message: %v", err)
				}
			}
		}(conn)
	}

	wg.Wait()

	endTime := time.Now()
	log.Printf("Sent messages from %d clients in %v\n", clientCount, endTime.Sub(startTime))
}
