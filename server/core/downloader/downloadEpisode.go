package downloader

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func DownloadEpisode(animeUrlRequest string) error {
	fmt.Println("Download Episode")
	req, err := http.NewRequest("GET", animeUrlRequest, nil)
	if err != nil {
		return fmt.Errorf("create episode request: %w", err)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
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