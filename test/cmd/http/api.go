package http

import (
	"test/cmd/http/typeregistry"

	"github.com/gin-gonic/gin"
)

func Start() {

	container := typeregistry.CreateContainer()

	r := gin.Default()
	typeregistry.RegisterRoutes(container, r)
	r.Run()
}
