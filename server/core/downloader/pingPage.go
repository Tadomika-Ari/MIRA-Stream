package downloader

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

func PingPage(animeUrlRequest string) (bool, error) {
	fmt.Println("Get Episode Link")
	jar, err := cookiejar.New(nil)
	Client := &http.Client{Jar: jar, Timeout: 15 * time.Second}
	if err != nil {
		fmt.Println("Error cookiejar")
		return false, err
	}
	req, _ := http.NewRequest("GET", animeUrlRequest, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:130.0) Gecko/20100101 Firefox/130.0")
	resp, err := Client.Do(req)
	if err != nil {
		return false, fmt.Errorf("request episode page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, fmt.Errorf("episode page returned HTTP %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return true, nil
}