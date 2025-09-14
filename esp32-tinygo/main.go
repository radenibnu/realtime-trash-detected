package main

import (
	"bytes"
	"fmt"
	"machine"
	"net/http"
	"time"
)

func sendEvent() {
	jsonStr := []byte(`{"event":"trash_detected","location":"Zone A"}`)
	resp, err := http.Post("http://10.120.227.208:8080/event", "application/json", bytes.NewBuffer(jsonStr))
	if err != nil {
		fmt.Println("Error sending:", err)
		return
	}
	resp.Body.Close()
}

func main() {
	// Optional: pakai LED built-in untuk indikator
	led := machine.LED
	led.Configure(machine.PinConfig{Mode: machine.PinOutput})

	for {
		led.High()
		sendEvent() // kirim dummy event ke server
		led.Low()
		time.Sleep(5 * time.Second)
	}
}
