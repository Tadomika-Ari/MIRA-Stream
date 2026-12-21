package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"

	core "server/server/core"
)

func ConstructPath(cfg core.Conf, episode downloader) string {
	var path string
	nb := strconv.Itoa(episode.Episode)
	path += cfg.Folder.VideoF + "/" + episode.Name + "/" + episode.Name + " episode " + nb + ".mp4"
	return path
}

func DownloadFile(master string, episode downloader, cfg core.Conf) error {
	fmt.Println("DownloadFile")
	if master == "" {
		fmt.Println("debug")
		return errors.New("no master")
	}
	path := ConstructPath(cfg, episode)
	fmt.Println(path)
	cmd := exec.Command("ffmpeg", "-version")
	if err := cmd.Run(); err != nil {
		fmt.Println("debug")
		return errors.New("No ffmpeg. Need ffmpeg for work")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd = exec.CommandContext(ctx, "ffmpeg", "-i", master, "-c", "copy", path)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("download interrupted: %w", ctx.Err())
		}
		return fmt.Errorf("ffmpeg failed: %w", err)
	}
	fmt.Println("Finish")
	return nil
}
