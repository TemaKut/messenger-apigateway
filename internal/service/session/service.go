package sessionsvc

import (
	"context"
	"github.com/google/uuid"
)

type Service struct {
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) SessionCreate(ctx context.Context) (string, error) {

	return uuid.New().String(), nil
}

func (s *Service) SessionDestroy(ctx context.Context, sessionId string) {

}

func (s *Service) SessionAsContext(ctx context.Context, id string) context.Context {
	// get session

	return ctx
}
