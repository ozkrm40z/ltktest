package handlers

import (
	"test/src/domain/contracts"

	"github.com/gin-gonic/gin"
)

type GetEventsHandler struct {
	eventManager contracts.EventsManager
}

func NewGetEventsHandler(eventManager contracts.EventsManager) *GetEventsHandler {
	return &GetEventsHandler{
		eventManager: eventManager,
	}
}

func (h *GetEventsHandler) Handle(ctx *gin.Context) {

}
