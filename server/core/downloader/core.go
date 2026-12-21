package downloader

import (
	"fmt"
	core "server/server/core"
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

func RequestDownloadSeason(nameAnime string, cfg core.Conf) error {
	fmt.Println("Request : ", nameAnime)
	url := "https://anime-sama.tv/catalogue/evangelion/saison1/vostfr/"
	var onQueue queuedowloader
	onQueue.AnimeName = nameAnime
	err := Queuedowloader(onQueue, url, cfg)
	if err != nil {
		return err
	}
	return nil
}