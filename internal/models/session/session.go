package sessionmodels

import "github.com/google/uuid"

type Session struct {
	id        string
	userId    *string
	isBlocked bool
}

func NewSession() *Session {
	return &Session{
		id: uuid.New().String(),
	}
}

func (s *Session) Id() string {
	return s.id
}

func (s *Session) UserId() *string {
	return s.userId
}

func (s *Session) SetUserId(userId *string) {
	s.userId = userId
}

func (s *Session) IsBlocked() bool {
	return s.isBlocked
}

func (s *Session) SetIsBlocked(isBlocked bool) {
	s.isBlocked = isBlocked
}
