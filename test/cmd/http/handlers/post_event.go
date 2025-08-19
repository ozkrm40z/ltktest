package handlers

import (
	"test/src/domain/contracts"

	"github.com/gin-gonic/gin"
)

type PostEventHandler struct {
	eventManager contracts.EventsManager
}

func NewPostEventHandler(eventManager contracts.EventsManager) *PostEventHandler {
	return &PostEventHandler{
		eventManager: eventManager,
	}
}

func (h *PostEventHandler) Handle(ctx *gin.Context) {

}
