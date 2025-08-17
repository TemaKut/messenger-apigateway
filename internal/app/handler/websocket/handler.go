package websocket

import (
	"context"
	"github.com/TemaKut/messenger-apigateway/internal/app/logger"
	"golang.org/x/net/websocket"
)

type Handler struct {
	sessionService  SessionService
	delegateService DelegateService
	logger          *logger.Logger

	connectionStorage *sessionConnectionsStorage
}

func NewHandler(
	sessionService SessionService,
	delegateService DelegateService,
	logger *logger.Logger,
) *Handler {
	return &Handler{
		sessionService:    sessionService,
		delegateService:   delegateService,
		connectionStorage: newSessionConnectionsStorage(),
		logger:            logger,
	}
}

func (h *Handler) Handle(conn *websocket.Conn) {
	h.logger.Debugf("new websocket connection")

	sessionId, err := h.sessionService.SessionCreate(conn.Request().Context())
	if err != nil {
		h.logger.Errorf("session create failed: %v", err)

		return
	}

	h.connectionStorage.add(sessionId, conn)

	defer func() {
		h.logger.Debugf("close websocket connection")

		_ = h.connectionStorage.destroy(sessionId)
	}()
}

func (h *Handler) handleRequests(ctx context.Context, sessionId string) error {
	return nil
}
