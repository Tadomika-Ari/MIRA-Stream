package downloader

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"

	core "server/server/core"
)

func Queuedowloader(queue queuedowloader, url string, cfg core.Conf) error {
	fmt.Println("QueueDownloader")
	if queue.AnimeName == "" {
		return errors.New("No order in queue")
	}
	if url == "" {
		fmt.Println("Anime url get is nil. Download pass")
		return errors.New("error 5")
	}
	season := regexp.MustCompile(`saison([0-9]+)`).FindStringSubmatch(url)
	language := regexp.MustCompile(`([^/]+)/?$`).FindStringSubmatch(url)
	if len(season) > 2 || len(language) > 2 {
		return  errors.New("Error with get season or language")
	}
	seasonInt, err := strconv.Atoi(season[1])
	if err != nil {
		return errors.New("Nb season not found")
	}
	list, err := GetEpisodeLink(url, queue, seasonInt, language[1])
	if err != nil {
		fmt.Println("Error with anime downloder, download pass")
	}
	fmt.Println(list)
	for _, episode := range list.Queue {
		GetMaster(episode, cfg)
	}
	return nil
}