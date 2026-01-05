package main

import (
	"log"
	"net/http"

	"bridge/ws"
)

func main() {
	http.HandleFunc("/ws", ws.HandleWS)

	log.Println("🔌 Bridge running at ws://localhost:8123/ws")
	log.Fatal(http.ListenAndServe(":8123", nil))
}
