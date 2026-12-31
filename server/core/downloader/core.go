package downloader

import (
	"errors"
	"fmt"
	core "server/server/core"
	"strings"
	"strconv"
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

func RequestDownloadSeasonBySearch(urlAnime []string, nb int, season int, cfg core.Conf) error {
	if nb == -1 {
		return errors.New("Number not give. Please select a anime to download")
	}
	fmt.Println("Link find : ", urlAnime)
	var onQueue queuedowloader
	var url string
	onQueue.AnimeName = urlAnime[nb]
	seasonNb := strconv.Itoa(season)
	if strings.HasSuffix(urlAnime[nb], "/") {
		url = urlAnime[nb] + "saison" + seasonNb + "/vostfr/"
	} else {
		url = urlAnime[nb] + "/saison" + seasonNb + "/vostfr/"
 	}
	boolean, err := PingPage(url)
	if err != nil {
		fmt.Println(boolean)
		return  errors.New("Anime Not exist")
	}
	err = Queuedowloader(onQueue, url, cfg)
	if err != nil {
		return err
	}
	return nil
}

func RequestDownloadSeason(nameAnime string, season int, cfg core.Conf) error {
	seasonNb := strconv.Itoa(season)
	url := "https://anime-sama.tv/catalogue/" + nameAnime + "/saison" + seasonNb + "/vostfr/"
	boolean, err := PingPage(url)
	if err != nil {
		fmt.Println(boolean)
		return  errors.New("Anime Not exist")
	}
	fmt.Println("Request : ", nameAnime)
	var onQueue queuedowloader
	onQueue.AnimeName = nameAnime
	err = Queuedowloader(onQueue, url, cfg)
	if err != nil {
		return err
	}
	return nil
}