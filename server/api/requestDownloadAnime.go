package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	core "server/server/core"
	downloader "server/server/core/downloader"
)

type DownloadAnimeRequest struct {
	NameAnime string `json:"nameAnime"`
	NbSeason int `json:"nbSeason"`
	
}

func RequestDownloadAnime(cfg core.Conf) error {
	http.HandleFunc("/api/download/order", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")

			var request DownloadAnimeRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			fmt.Println(request.NameAnime, request.NbSeason)
			err := downloader.RequestDownloadSeason(request.NameAnime, request.NbSeason, cfg)

			if err := json.NewEncoder(w).Encode(err); err != nil {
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
