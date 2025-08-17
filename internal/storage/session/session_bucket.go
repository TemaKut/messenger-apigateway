package sessionstorage

import (
	sessionmodels "github.com/TemaKut/messenger-apigateway/internal/models/session"
)

type sessionsBucket struct {
	sessions map[string]*sessionmodels.Session
}

func newSessionsBucket() *sessionsBucket {
	return &sessionsBucket{
		sessions: make(map[string]*sessionmodels.Session),
	}
}

func (s *sessionsBucket) get(id string) (*sessionmodels.Session, bool) {
	session, ok := s.sessions[id]

	return session, ok
}

func (s *sessionsBucket) set(session *sessionmodels.Session) {
	s.sessions[session.Id()] = session
}

func (s *sessionsBucket) delete(id string) {
	delete(s.sessions, id)
}
