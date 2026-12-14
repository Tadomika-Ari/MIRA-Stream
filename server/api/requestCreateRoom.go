package api

import (
	"net/http"
	"encoding/json"
	"fmt"

	core "server/server/core"
	session "server/server/core/sessionshare"
)


func RequestCreateRoom(cfg *core.Conf) error {
	http.HandleFunc("/api/room/create", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var request session.RequestCreateRoom
		switch r.Method {
		case http.MethodPost:
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			result, err := session.CreateRoom(cfg, request)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
			if err := json.NewEncoder(w).Encode(result); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprintln(w, "Erreur d'encodage JSON")
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte("Méthode non autorisée"))
		}
	})
	return nil
}
