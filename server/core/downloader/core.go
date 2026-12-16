package downloader

import (
	"fmt"
)

type downloader struct {
	Name string
	Type string
	Url string
}

type queuedowloader struct {
	Queue []downloader
}

func dowloader() {
	fmt.Println("Downloader")
	var queue queuedowloader
	Queuedowloader(queue)
}