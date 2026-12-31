package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	core "server/server/core"
	downloader "server/server/core/downloader"
)

type SearchRequest struct {
	NameAnime string `json:"nameAnime"`
	NbSeason int `json:"nbSeason"`	
}

func RequestSearch(cfg core.Conf) error {
	http.HandleFunc("/api/download/search/{name}", func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		animeName := r.PathValue("name")
		fmt.Println(animeName)
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			list, err := downloader.GetCatalogue(animeName, -1)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err := json.NewEncoder(w).Encode(list); err != nil {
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
