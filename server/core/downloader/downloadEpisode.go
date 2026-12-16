package downloader

import (
	"fmt"
	"net/http"
)

func downloadEpisode(animeRequest downloader) error {
	fmt.Println("Download Episode")
	url := animeRequest.Url
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("req err with downloadEpisode")
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("resp err")
	}
	fmt.Println(resp)
	return nil
}