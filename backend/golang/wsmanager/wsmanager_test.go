package wsmanager

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

func setupWsTestServer(t *testing.T, sm *SessionManager) net.Listener {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			if _, err = ws.Upgrade(conn); err != nil {
				_ = conn.Close()
				continue
			}

			if _, err = sm.Register(conn); err != nil {
				_ = conn.Close()
			}
		}
	}()

	return ln
}

func dial(t *testing.T, ln net.Listener) net.Conn {
	t.Helper()

	conn, _, _, err := ws.DefaultDialer.Dial(context.Background(), "ws://"+ln.Addr().String()+"/ws")
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	return conn
}

func TestConnectionRegistrationAndMessageReceive(t *testing.T) {
	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	conn := dial(t, ln)
	defer conn.Close()

	message := []byte("hello websocket")
	if err := wsutil.WriteClientMessage(conn, ws.OpText, message); err != nil {
		t.Fatal(err)
	}

	select {
	case data := <-sm.DataChannel():
		if data.ConnectionID != 0 {
			t.Fatalf("connection id = %d, want 0", data.ConnectionID)
		}
		if string(data.Message) != string(message) {
			t.Fatalf("message = %q, want %q", data.Message, message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for message")
	}
}

func TestUnicastAndBroadcast(t *testing.T) {
	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	conn := dial(t, ln)
	defer conn.Close()

	reply := []byte("server reply")
	sm.Broadcast(reply, DataTypeText)

	msg, op, err := wsutil.ReadServerData(conn)
	if err != nil {
		t.Fatal(err)
	}
	if op != ws.OpText || string(msg) != string(reply) {
		t.Fatalf("unexpected response op=%v msg=%q", op, msg)
	}
}

func TestBroadcastToMultipleClients(t *testing.T) {
	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	const clientCount = 3
	conns := make([]net.Conn, clientCount)
	for i := range clientCount {
		conns[i] = dial(t, ln)
		defer conns[i].Close()
	}

	broadcastMessage := []byte("broadcast test")
	sm.Broadcast(broadcastMessage, DataTypeText)

	for i, conn := range conns {
		msg, _, err := wsutil.ReadServerData(conn)
		if err != nil || string(msg) != string(broadcastMessage) {
			t.Fatalf("client %d expected %q, got %q err=%v", i, broadcastMessage, msg, err)
		}
	}
}

func TestStartPeriodicSenderStop(t *testing.T) {
	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	conn := dial(t, ln)
	defer conn.Close()

	stop := sm.StartPeriodicSender(50*time.Millisecond, []byte("tick"), DataTypeText)
	defer stop()

	if _, _, err := wsutil.ReadServerData(conn); err != nil {
		t.Fatal(err)
	}

	stop()
	time.Sleep(100 * time.Millisecond)

	conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	if _, _, err := wsutil.ReadServerData(conn); err == nil {
		t.Fatal("expected no more periodic messages after stop")
	}
}

func TestClientDisconnectionHandling(t *testing.T) {
	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	conn := dial(t, ln)

	if err := wsutil.WriteClientMessage(conn, ws.OpText, []byte("ping")); err != nil {
		t.Fatal(err)
	}

	clientData := <-sm.DataChannel()
	connID := clientData.ConnectionID
	_ = conn.Close()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if sm.SessionCount() == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if sm.SessionCount() != 0 {
		t.Fatalf("expected session cleanup, count=%d", sm.SessionCount())
	}

	err := sm.Unicast(connID, []byte("too late"), DataTypeText)
	if !errors.Is(err, ErrNoSession) {
		t.Fatalf("expected ErrNoSession, got %v", err)
	}
}

func TestMulticastAndInvalidDataType(t *testing.T) {
	sm := NewSessionManager(16, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	conn := dial(t, ln)
	defer conn.Close()

	err := sm.Multicast([]uint64{0}, []byte("x"), DataType('x'))
	if !errors.Is(err, ErrInvalidDataType) {
		t.Fatalf("expected ErrInvalidDataType, got %v", err)
	}

	if err := sm.Unicast(0, []byte("ok"), DataTypeText); err != nil {
		t.Fatalf("unicast failed: %v", err)
	}

	msg, _, err := wsutil.ReadServerData(conn)
	if err != nil || string(msg) != "ok" {
		t.Fatalf("unexpected unicast response: %q err=%v", msg, err)
	}
}

func TestRegisterAfterClose(t *testing.T) {
	sm := NewSessionManager(8, false)
	sm.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_, err = sm.Register(conn)
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed, got %v", err)
	}
}

func TestLoadConnectClientsShort(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	const clients = 20
	var wg sync.WaitGroup
	wg.Add(clients)

	for range clients {
		go func() {
			defer wg.Done()
			conn := dial(t, ln)
			defer conn.Close()
			time.Sleep(20 * time.Millisecond)
		}()
	}

	wg.Wait()
	if sm.SessionCount() != clients {
		t.Fatalf("session count = %d, want %d", sm.SessionCount(), clients)
	}
}

func TestBinaryMessageHandling(t *testing.T) {
	sm := NewSessionManager(1000, false)
	ln := setupWsTestServer(t, sm)
	defer ln.Close()
	defer sm.Close()

	conn := dial(t, ln)
	defer conn.Close()

	payload := []byte{0x01, 0x02, 0x03}
	if err := wsutil.WriteClientMessage(conn, ws.OpBinary, payload); err != nil {
		t.Fatal(err)
	}

	select {
	case data := <-sm.DataChannel():
		if fmt.Sprintf("%v", data.Message) != fmt.Sprintf("%v", payload) {
			t.Fatalf("payload mismatch: %v", data.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for binary message")
	}
}
