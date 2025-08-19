package handlers

import (
	"test/src/domain/contracts"

	"github.com/gin-gonic/gin"
)

type GetEventByIdHandler struct {
	eventManager contracts.EventsManager
}

func NewGetEventsByIdHandler(eventManager contracts.EventsManager) *GetEventByIdHandler {
	return &GetEventByIdHandler{
		eventManager: eventManager,
	}
}

func (h *GetEventByIdHandler) Handle(ctx *gin.Context) {

}
