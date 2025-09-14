package controllers

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var Clients = make(map[*websocket.Conn]bool)
var Broadcast = make(chan map[string]string)
var Mu sync.Mutex

// upgrader dengan CheckOrigin biar gak 403
var Upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // izinkan semua origin (buat dev/testing)
	},
}

func HandleEvent(c *gin.Context) {
	var json map[string]string
	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// push ke channel
	go func() {
		Broadcast <- json
	}()

	c.JSON(http.StatusOK, gin.H{"status": "event received"})
}

func WSHandler(c *gin.Context) {
	ws, err := Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	Mu.Lock()
	Clients[ws] = true
	Mu.Unlock()

	// biar client tetap open, kita read dummy
	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			Mu.Lock()
			delete(Clients, ws)
			Mu.Unlock()
			break
		}
	}
}

// goroutine untuk broadcast pesan ke semua client
func StartBroadcaster() {
	for {
		msg := <-Broadcast
		Mu.Lock()
		for client := range Clients {
			client.WriteJSON(msg)
		}
		Mu.Unlock()
	}
}
