package typeregistry

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(container *Container, r *gin.Engine) {

	group := r.Group("/v1")

	group.POST("/events", container.PostEventHandler.Handle)
	group.GET("/events", container.EventsHandler.Handle)
	group.GET("/events/:id", container.EventByIdHandler.Handle)
}
