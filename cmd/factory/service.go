package factory

import (
	"github.com/TemaKut/messenger-apigateway/internal/app/handler/websocket"
	delegatesvc "github.com/TemaKut/messenger-apigateway/internal/service/delegate"
	sessionssvc "github.com/TemaKut/messenger-apigateway/internal/service/sessions"
	"github.com/google/wire"
)

var ServiceSet = wire.NewSet(
	delegatesvc.NewService,
	wire.Bind(new(websocket.DelegateService), new(*delegatesvc.Service)),

	sessionssvc.NewService,
	wire.Bind(new(websocket.SessionService), new(*sessionssvc.Service)),
)
