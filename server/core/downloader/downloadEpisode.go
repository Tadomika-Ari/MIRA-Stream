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

func DownloadEpisode(animeUrlRequest string) error {
	fmt.Println("Download Episode")
	jar, err := cookiejar.New(nil)
	Client := &http.Client{Jar: jar, Timeout: 15 * time.Second}
	if err != nil {
		fmt.Println("Error cookiejar")
		return err
	}
	req, _ := http.NewRequest("GET", animeUrlRequest, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:130.0) Gecko/20100101 Firefox/130.0")
	resp, err := Client.Do(req)
	if err != nil {
		return fmt.Errorf("request episode page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("episode page returned HTTP %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	body, _ := io.ReadAll(resp.Body)
	html := string(body)
	jetonMatch := regexp.MustCompile(`epsJeton\s*=\s*["']([^"']+)`).FindStringSubmatch(html)
	if len(jetonMatch) < 2 {
		return fmt.Errorf("episode page did not contain epsJeton")
	}
	jeton := jetonMatch[1]
	eps1Match := regexp.MustCompile(`(?s)\beps1\s*=\s*\[(.*?)\]`).FindStringSubmatch(html)
	if len(eps1Match) < 2 {
		return fmt.Errorf("episode page did not contain eps1")
	}
	episodeIDs := regexp.MustCompile(`["']lien:([^"']+)["']`).FindAllStringSubmatch(eps1Match[1], -1)
	fmt.Printf("Episode page responded with %s\n", resp.Status)
	fmt.Println(jeton, eps1Match[1])
	for _, episode := range episodeIDs {
		id := episode[1]
		baseURL := "https://anime-sama.tv/api/lien.php"
		params := url.Values{}
		params.Add("j", jeton)
		params.Add("l", id)
		baseURL += "?" + params.Encode()
		fmt.Println(baseURL)
		req, _ := http.NewRequest("GET", baseURL, nil)
		resp, err := Client.Do(req)
		if err != nil {
			return err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var link u
		err = json.Unmarshal(body, &link)
		fmt.Println("DEBUG : ", link.U)
		time.Sleep(2 * time.Second)
	}
	return nil
}