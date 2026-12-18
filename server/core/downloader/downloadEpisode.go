package downloader

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strings"
	"time"
)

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
	fmt.Println("taille :", len(html))
	fmt.Println("epsJeton présent :", strings.Contains(html, "epsJeton"))
	fmt.Println("eps1 présent :", strings.Contains(html, "eps1"))
	for _, m := range regexp.MustCompile(`<script[^>]+src="([^"]+)"`).FindAllStringSubmatch(html, -1) {
		fmt.Println("script :", m[1])
	}
	jeton := regexp.MustCompile(`epsJeton\s*=\s*["']([^"']+)`).FindStringSubmatch(html)
	eps1 := regexp.MustCompile(`(?s)\beps1\s*=\s*\[(.*?)\]`).FindStringSubmatch(html)
	fmt.Printf("Episode page responded with %s\n", resp.Status)
	fmt.Println(jeton, eps1)
	return nil
}