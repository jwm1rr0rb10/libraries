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
	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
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
	ErrClosed          = errors.New("session manager is closed")
)

// DataType represents the type of message.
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
	closed bool

	debug bool
}

func NewSessionManager(dataBuffer uint16, debug bool) *SessionManager {
	return &SessionManager{
		sessions: make(map[uint64]*Session),
		dataCh:   make(chan ClientData, dataBuffer),
		debug:    debug,
	}
}

func (sm *SessionManager) DataChannel() <-chan ClientData {
	return sm.dataCh
}

func (sm *SessionManager) SessionCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.sessions)
}

func (sm *SessionManager) Register(conn net.Conn) (uint64, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.closed {
		return 0, ErrClosed
	}

	connID := sm.nextID
	sm.nextID++

	session := &Session{conn: conn, connID: connID}
	sm.sessions[connID] = session

	go sm.handleConnection(connID, conn)

	return connID, nil
}

func (sm *SessionManager) Unregister(connID uint64) {
	sm.CloseClientConnection(connID)
}

func (sm *SessionManager) handleConnection(connID uint64, conn net.Conn) {
	defer sm.CloseClientConnection(connID)

	for {
		msg, op, err := wsutil.ReadClientData(conn)
		if err != nil {
			if sm.debug {
				sm.log("error reading message: %v", err)
			}
			return
		}

		if op != ws.OpText && op != ws.OpBinary {
			continue
		}

		if !sm.deliver(ClientData{ConnectionID: connID, Message: msg}) {
			return
		}
	}
}

func (sm *SessionManager) deliver(data ClientData) bool {
	sm.mu.RLock()
	if sm.closed {
		sm.mu.RUnlock()
		return false
	}
	ch := sm.dataCh
	sm.mu.RUnlock()

	select {
	case ch <- data:
		return true
	default:
		if sm.debug {
			sm.log("data channel full, dropping message from %d", data.ConnectionID)
		}
		return true
	}
}

func (sm *SessionManager) Unicast(connID uint64, data []byte, dataType DataType) error {
	sm.mu.RLock()
	session, ok := sm.sessions[connID]
	sm.mu.RUnlock()

	if !ok {
		return ErrNoSession
	}

	return sm.writeMessage(session, data, dataType)
}

func (sm *SessionManager) Multicast(group []uint64, data []byte, dataType DataType) error {
	errs := new(multierror.Error)
	for _, connID := range group {
		if err := sm.Unicast(connID, data, dataType); err != nil {
			sm.log("error multicast to client %d: %v", connID, err)
			errs = multierror.Append(errs, errors.Wrap(err, fmt.Sprintf("multicast failed to %d", connID)))
		}
	}

	return errs.ErrorOrNil()
}

func (sm *SessionManager) Broadcast(data []byte, dataType DataType) {
	sm.mu.RLock()
	ids := make([]uint64, 0, len(sm.sessions))
	for connID := range sm.sessions {
		ids = append(ids, connID)
	}
	sm.mu.RUnlock()

	for _, connID := range ids {
		if err := sm.Unicast(connID, data, dataType); err != nil {
			sm.log("error broadcast to client %d: %v", connID, err)
		}
	}
}

// StartPeriodicSender broadcasts data on interval and returns a stop function.
func (sm *SessionManager) StartPeriodicSender(interval time.Duration, data []byte, dataType DataType) func() {
	stop := make(chan struct{})
	var stopOnce sync.Once

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				sm.Broadcast(data, dataType)
			case <-stop:
				return
			}
		}
	}()

	return func() { stopOnce.Do(func() { close(stop) }) }
}

func (sm *SessionManager) CloseClientConnection(connID uint64) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session, ok := sm.sessions[connID]
	if !ok {
		return
	}

	if err := session.Close(); err != nil && sm.debug {
		sm.log("error closing session %d: %v", connID, err)
	}

	delete(sm.sessions, connID)
}

func (sm *SessionManager) Close() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.closed {
		return
	}
	sm.closed = true

	for connID, session := range sm.sessions {
		_ = session.Close()
		delete(sm.sessions, connID)
	}

	close(sm.dataCh)
}

func (sm *SessionManager) writeMessage(session *Session, data []byte, dataType DataType) error {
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

func (sm *SessionManager) log(msg string, args ...interface{}) {
	if sm.debug {
		log.Printf(msg, args...)
	}
}
