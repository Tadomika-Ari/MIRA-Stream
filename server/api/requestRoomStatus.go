package api

import (
	"net/http"
	"strconv"

	core "server/server/core"
	session "server/server/core/sessionshare"
)

func RequestRoomStatus(cfg *core.Conf) {
	http.HandleFunc("/api/room/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Identifiant de salon invalide", http.StatusBadRequest)
			return
		}
		if !session.PingRoom(cfg, id) {
			http.Error(w, "Salon introuvable", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
