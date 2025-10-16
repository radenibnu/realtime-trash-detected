package routes

import (
	"go-server/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Serve dashboard
	r.StaticFile("/", "../web-dashboard/index.html")

	// Serve folder upload biar gambar bisa diakses via URL
	r.Static("/uploads", "./uploads")

	// Endpoint API
	r.POST("/event", controllers.HandleEvent)
	r.POST("/upload", controllers.UploadImage)
	r.GET("/ws", controllers.WSHandler)

	return r
}
