package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"bridge/protocol"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // localhost only
	},
}

var clients = make(map[*websocket.Conn]bool)

func HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	clients[conn] = true
	log.Println("Client connected")

	for {
		var msg protocol.Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Println("Read error:", err)
			delete(clients, conn)
			break
		}

		log.Printf("📩 [%s] %s\n", msg.Source, msg.Type)

		broadcast(msg)
	}
}

func broadcast(msg protocol.Message) {
	msgBytes, _ := json.Marshal(msg)

	for client := range clients {
		client.WriteMessage(websocket.TextMessage, msgBytes)
	}
}
