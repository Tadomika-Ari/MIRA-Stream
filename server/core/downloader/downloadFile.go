package downloader

import (
	"fmt"
	"errors"
	"os/exec"
)

func downloadFile(master string) error {
	fmt.Println("DownloadFile")
	if master == "" {
		return errors.New("no master") 
	}
	cmd := exec.Command("ffmpeg", "-version")
	if err := cmd.Run(); err != nil {
		return errors.New("No ffmpeg. Need ffmpeg for work")
	}
	cmd = exec.Command("")
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := cmd.Run(); err != nil {
			fmt.Println("error with ffmpeg in downloader")
			return
		}
	}()
	select {
	case <-done:
		fmt.Println("Finish")
	default:
		fmt.Println("Not Finish")
	}
	return nil
}