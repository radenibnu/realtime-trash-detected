package main

import (
	"go-server/controllers"
	"go-server/routes"
)

func main() {
	go controllers.StartBroadcaster() // jalankan listener broadcast

	r := routes.SetupRouter()
	r.Run("0.0.0.0:8080")
}
