package websocket

import (
	"fmt"
	"golang.org/x/net/websocket"
	"sync"
)

type sessionConnectionsStorage struct {
	connections map[string]*websocket.Conn
	mu          sync.Mutex
}

func newSessionConnectionsStorage() *sessionConnectionsStorage {
	return &sessionConnectionsStorage{
		connections: make(map[string]*websocket.Conn),
	}
}

func (s *sessionConnectionsStorage) add(sessionId string, conn *websocket.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connections[sessionId] = conn
}

func (s *sessionConnectionsStorage) get(sessionId string) (*websocket.Conn, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	conn, ok := s.connections[sessionId]

	return conn, ok
}

func (s *sessionConnectionsStorage) destroy(sessionId string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conn, ok := s.connections[sessionId]
	if ok {
		return nil
	}

	defer delete(s.connections, sessionId)

	if err := conn.Close(); err != nil {
		return fmt.Errorf("error close connection. %w", err)
	}

	return nil
}
