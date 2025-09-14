package routes

import (
	"go-server/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// serve index.html
	r.StaticFile("/", "../web-dashboard/index.html")

	// endpoint API
	r.POST("/event", controllers.HandleEvent)
	r.GET("/ws", controllers.WSHandler)

	return r
}
