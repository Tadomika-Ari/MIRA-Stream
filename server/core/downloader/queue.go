package downloader

import (
	"fmt"
	"time"
	"errors"
)

func Queuedowloader(queue queuedowloader) error {
	fmt.Println("QueueDownloader")
	currentTime := time.Now()
	fmt.Println(currentTime)
	if queue.Queue == nil {
		return errors.New("No order in queue")
	}
	for _, animeRequest := range queue.Queue {
		if animeRequest.Url == "" {
			fmt.Println("Anime url get is nil. Download pass")
			continue
		}
		if animeRequest.Name == "" || animeRequest.Type == "" {
			fmt.Println("Information in anime Request are nil. Error can be appaer")
		}
		err := DownloadEpisode(animeRequest.Url)
		if err != nil {
			fmt.Println("Error with anime downloder, download pass")
		}

	}
	return nil
}