package downloader

import (
	"fmt"
)

type downloader struct {
	Name string
	Type string
	Episode int
	Season int
	Language string
	Url string
}

type queuedowloader struct {
	AnimeName string
	Queue []downloader
}

func RequestDownloadSeason(nameAnime string) error {
	fmt.Println("Request : ", nameAnime)
	url := "https://anime-sama.tv/catalogue/evangelion/saison1/vostfr/"
	var onQueue queuedowloader
	onQueue.AnimeName = nameAnime
	err := Queuedowloader(onQueue, url)
	if err != nil {
		return err
	}
	return nil
}