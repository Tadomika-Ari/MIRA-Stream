package downloader

import (
	"fmt"
	"time"
	"errors"
)

func Queuedowloader(queue queuedowloader, url string) error {
	fmt.Println("QueueDownloader")
	currentTime := time.Now()
	fmt.Println(currentTime)
	if queue.AnimeName == "" {
		return errors.New("No order in queue")
	}
	if url == "" {
		fmt.Println("Anime url get is nil. Download pass")
		return errors.New("error 5")
	}
	list, err := GetEpisodeLink(url, queue)
	if err != nil {
		fmt.Println("Error with anime downloder, download pass")
	}
	fmt.Println(list)
	return nil
}