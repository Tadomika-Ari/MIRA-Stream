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

type roomControl struct {
	Action string 	`json:"action"`
	Time float64	`json:"time"`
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
			var mess roomControl
			err = conn.ReadJSON(&mess)
			fmt.Println(mess.Action, mess.Time)
			if err := conn.WriteJSON(mess); err != nil {
				fmt.Println("Error write json", err)
				break
			}
		}
	})
	return nil
}
