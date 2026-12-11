package api

import (
	"net/http"
	"encoding/json"

	core "server/server/core"
	session "server/server/core/sessionshare"
)


func RequestDeleteRoom(cfg *core.Conf) error {
	http.HandleFunc("/api/room/delete", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var request session.RequestDeleteRoom
		switch r.Method {
		case http.MethodPost:
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			err := session.DeleteRoom(cfg, request)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte("Méthode non autorisée"))
		}
	})
	return nil
}
