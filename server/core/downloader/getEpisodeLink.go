package downloader

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type u struct {
	U string `json:"u"`
	Erreur string `json:"erreur"`
}

func GetEpisodeLink(animeUrlRequest string, queueRequest queuedowloader, season int, language string) (queuedowloader, error) {
	fmt.Println("Get Episode Link")
	jar, err := cookiejar.New(nil)
	Client := &http.Client{Jar: jar, Timeout: 15 * time.Second}
	if err != nil {
		fmt.Println("Error cookiejar")
		return queueRequest, err
	}
	req, _ := http.NewRequest("GET", animeUrlRequest, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:130.0) Gecko/20100101 Firefox/130.0")
	resp, err := Client.Do(req)
	if err != nil {
		return queueRequest, fmt.Errorf("request episode page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return queueRequest, fmt.Errorf("episode page returned HTTP %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	jetonMatch := regexp.MustCompile(`epsJeton\s*=\s*["']([^"']+)`).FindStringSubmatch(html)
	if len(jetonMatch) < 2 {
		return queueRequest, fmt.Errorf("episode page did not contain epsJeton")
	}
	jeton := jetonMatch[1]
	eps1Match := regexp.MustCompile(`(?s)\beps1\s*=\s*\[(.*?)\]`).FindStringSubmatch(html)
	if len(eps1Match) < 2 {
		return queueRequest, fmt.Errorf("episode page did not contain eps1")
	}
	episodeIDs := regexp.MustCompile(`["']lien:([^"']+)["']`).FindAllStringSubmatch(eps1Match[1], -1)
	fmt.Printf("Episode page responded with %s\n", resp.Status)
	nb := len(episodeIDs)
	fmt.Println("nb episode : ", nb)
	for i, episode := range episodeIDs {
		id := episode[1]
		baseURL := "https://anime-sama.tv/api/lien.php"
		params := url.Values{}
		params.Add("j", jeton)
		params.Add("l", id)
		baseURL += "?" + params.Encode()
		req, _ := http.NewRequest("GET", baseURL, nil)
		resp, err := Client.Do(req)
		if err != nil {
			return queueRequest, err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var link u
		err = json.Unmarshal(body, &link)
		var tmp downloader
		tmp.Name = queueRequest.AnimeName
		tmp.Type = "anime"
		tmp.Episode = i + 1
		tmp.Season = season
		tmp.Language = language
		tmp.Url = link.U
		queueRequest.Queue = append(queueRequest.Queue, tmp)
		time.Sleep(2 * time.Second)
	}
	return queueRequest, nil
}