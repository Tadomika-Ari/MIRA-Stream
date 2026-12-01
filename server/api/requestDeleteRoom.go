package api

import (
	"net/http"

	core "server/server/core"
	session "server/server/core/sessionshare"
)


func RequestDeleteRoom(cfg core.Conf) error {
	http.HandleFunc("/api/room/delete", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var request session.RequestDeleteRoom

		err := session.DeleteRoom(cfg, request)

		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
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
