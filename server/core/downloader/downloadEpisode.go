package downloader

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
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
	resp, err := Client.Get(animeUrlRequest)
	if err != nil {
		return fmt.Errorf("request episode page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("episode page returned HTTP %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	fmt.Printf("Episode page responded with %s\n", resp.Status)
	return nil
}