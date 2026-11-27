package api

import (
	"net/http"

	core "server/server/core"
	session "server/server/core/sessionshare"
)

func RequestStopSession(cfg core.Conf) error {
	http.HandleFunc("/api/sessionshare/stop", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		url, err := session.CreateSession(cfg)
		if url == "" || err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if cfg.SessionShare.SessionShareUrl == "" {
			w.WriteHeader(http.StatusNotFound)
			return 
		}
		switch r.Method {
		case http.MethodGet:

			if err := session.StopSession(cfg); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return 
			}
			w.Header().Set("Content-Type", "application/json")
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte("Méthode non autorisée"))
		}
	})
	return nil
}
