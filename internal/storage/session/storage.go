package sessionstorage

import (
	sessionmodels "github.com/TemaKut/messenger-apigateway/internal/models/session"
	"sync"
)

// Storage is in-memory session storage
type Storage struct {
	sessionBucket      *sessionsBucket
	userSessionsBucket *userSessionBucket

	mu sync.Mutex
}

func NewStorage() *Storage {
	return &Storage{
		sessionBucket:      newSessionsBucket(),
		userSessionsBucket: newUserSessionBucket(),
	}
}

func (s *Storage) Save(session *sessionmodels.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessionBucket.set(session)

	if userId := session.UserId(); userId != nil {
		s.userSessionsBucket.userSessionAdd(*userId, session.Id())
	}
}

func (s *Storage) Session(id string) (*sessionmodels.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessionBucket.get(id)
	if !ok {
		return nil, ErrSessionNotFound
	}

	return session, nil
}

func (s *Storage) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessionBucket.get(id)
	if !ok {
		return
	}

	if userId := session.UserId(); userId != nil {
		s.userSessionsBucket.userSessionRemove(*userId, session.Id())
	}

	s.sessionBucket.delete(session.Id())
}

func (s *Storage) UserSessions(userId string) []*sessionmodels.Session {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionIds := s.userSessionsBucket.getUserSessions(userId)

	result := make([]*sessionmodels.Session, 0, len(sessionIds))

	for _, sessionId := range sessionIds {
		session, ok := s.sessionBucket.get(sessionId)
		if !ok {
			continue
		}

		result = append(result, session)
	}

	return result
}
