package api

import (
	"fmt"
	"net/http"
	"github.com/gorilla/websocket"
	"strconv"

	session "server/server/core/sessionshare"
	core "server/server/core"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
       return true
    },
}

func WebSocketRoomControl(cfg *core.Conf) error {
	http.HandleFunc("/api/sessionshare/{id}/control", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Println(id)
		if session.PingRoom(cfg, id) == false {
			w.WriteHeader(http.StatusNotFound)
			return 
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			fmt.Println("Error upgrading:", err)
			return
		}
		defer conn.Close()
		// Listen for incoming messages
		for {
			// Read message from the client
			_, message, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("Error reading message:", err)
				break
			}
			fmt.Printf("Received: %s\\n", message)
			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				fmt.Println("Error writing message:", err)
				break
			}
		}
	})
	return nil
}
