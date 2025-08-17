package websocket

import (
	"context"
	delegatedto "github.com/TemaKut/messenger-apigateway/internal/dto/delegate"
)

type DelegateService interface {
	OnUserRegisterRequest(
		ctx context.Context,
		req delegatedto.UserRegisterRequest,
	) (delegatedto.UserRegisterResponse, error)
}

type SessionService interface {
	SessionCreate(ctx context.Context) (string, error)
}
