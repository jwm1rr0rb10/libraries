package wsmanager

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"github.com/hashicorp/go-multierror"
	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"
)

type Session struct {
	conn   net.Conn
	connID uint64
}

func (s *Session) Close() error {
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

var (
	ErrNoSession       = errors.New("no session")
	ErrInvalidDataType = errors.New("invalid data type")
)

// DataType represents the type of message
type DataType byte

const (
	DataTypeText   DataType = 'd'
	DataTypeBinary DataType = 'b'
)

type ClientData struct {
	ConnectionID uint64
	Message      []byte
}

type SessionManager struct {
	mu       sync.RWMutex
	sessions map[uint64]*Session

	nextID uint64
	dataCh chan ClientData

	debug bool
}

func NewSessionManager(dataBuffer uint16, debug bool) *SessionManager {
	return &SessionManager{
		sessions: make(map[uint64]*Session),
		nextID:   0,
		dataCh:   make(chan ClientData, dataBuffer),
		debug:    debug,
	}
}

func (sm *SessionManager) DataChannel() <-chan ClientData {
	return sm.dataCh
}

func (sm *SessionManager) Register(conn net.Conn) uint64 {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	connID := sm.nextID
	sm.nextID++

	session := &Session{conn: conn, connID: connID}
	sm.sessions[connID] = session

	go sm.handleConnection(connID, conn)

	return connID
}

func (sm *SessionManager) Unregister(connID uint64) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	delete(sm.sessions, connID)
}

func (sm *SessionManager) handleConnection(connID uint64, conn net.Conn) {
	defer func() {
		sm.CloseClientConnection(connID)
	}()

	for {
		// Read data sent by the client
		msg, op, err := wsutil.ReadClientData(conn)
		if err != nil {
			// Handle client disconnects and other errors
			if sm.debug {
				sm.log("Error reading message: %v", err)
			}
			return
		}

		if op != ws.OpText && op != ws.OpBinary {
			// We are focusing on text and binary messages here.
			// Other opcodes can be handled as needed.
			continue
		}

		// Send the received message to the channel
		clientData := ClientData{ConnectionID: connID, Message: msg}

		sm.dataCh <- clientData
	}
}

func (sm *SessionManager) Unicast(connID uint64, data []byte, dataType DataType) error {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, ok := sm.sessions[connID]
	if !ok {
		return ErrNoSession
	}

	var opCode ws.OpCode

	switch dataType {
	case DataTypeText:
		opCode = ws.OpText
	case DataTypeBinary:
		opCode = ws.OpBinary
	default:
		return ErrInvalidDataType
	}

	return wsutil.WriteServerMessage(session.conn, opCode, data)
}

func (sm *SessionManager) Multicast(group []uint64, data []byte, dataType DataType) error {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	errs := new(multierror.Error)
	for _, connID := range group {
		err := sm.Unicast(connID, data, dataType)
		if err != nil {
			sm.log("Error anycast to client %d: %v", connID, err)
			errs = multierror.Append(errs, errors.Wrap(err, fmt.Sprintf("anycast failed to %d", connID)))
		}
	}

	return errs
}

func (sm *SessionManager) Broadcast(data []byte, dataType DataType) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	for _, session := range sm.sessions {
		err := sm.Unicast(session.connID, data, dataType)
		if err != nil {
			sm.log("Error anycast to client %d: %v", session.connID, err)
		}
	}
}

func (sm *SessionManager) StartPeriodicSender(interval time.Duration, data []byte, dataType DataType) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				sm.Broadcast(data, dataType)
			}
		}
	}()
}

func (sm *SessionManager) CloseClientConnection(connID uint64) {
	sm.log("CloseClientConnection: %d", connID)

	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.log("find session: %d", connID)
	session, ok := sm.sessions[connID]
	if ok {
		sm.log("close session: %d", connID)
		err := session.Close()
		if err != nil {
			sm.log("Error closing session %d: %v", connID, err)
		}

		sm.log("delete session: %d", connID)
		delete(sm.sessions, connID)
		sm.log("len: %d", len(sm.sessions))
	}
}

func (sm *SessionManager) Close() {
	close(sm.dataCh)
}

func (sm *SessionManager) log(msg string, args ...interface{}) {
	if sm.debug {
		log.Printf(msg, args...)
	}
}
