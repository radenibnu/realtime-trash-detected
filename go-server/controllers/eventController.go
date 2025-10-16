package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var Clients = make(map[*websocket.Conn]bool)
var Broadcast = make(chan map[string]string, 10)
var Mu sync.Mutex

var Upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Handle event POST (JSON)
func HandleEvent(c *gin.Context) {
	var payload map[string]string
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	select {
	case Broadcast <- payload:
	default:
	}
	c.JSON(http.StatusOK, gin.H{"status": "event received"})
}

// Handle image upload
func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no image uploaded"})
		return
	}

	os.MkdirAll("./uploads", os.ModePerm)
	filename := fmt.Sprintf("capture_%d.jpg", time.Now().UnixNano())
	filePath := filepath.Join("uploads", filename)

	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	url := "/uploads/" + filename
	payload := map[string]string{
		"event":     "human_detected",
		"location":  "Laptop Camera",
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		"image_url": url,
	}

	Broadcast <- payload
	c.JSON(http.StatusOK, gin.H{"status": "uploaded", "url": url})
}

// WebSocket untuk dashboard
func WSHandler(c *gin.Context) {
	ws, err := Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	Mu.Lock()
	Clients[ws] = true
	Mu.Unlock()

	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			Mu.Lock()
			delete(Clients, ws)
			Mu.Unlock()
			ws.Close()
			break
		}
	}
}

// Goroutine untuk broadcast ke dashboard
func StartBroadcaster() {
	for msg := range Broadcast {
		Mu.Lock()
		for client := range Clients {
			client.WriteJSON(msg)
		}
		Mu.Unlock()
	}
}
