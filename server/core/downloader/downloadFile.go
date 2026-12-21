package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd = exec.CommandContext(ctx, "ffmpeg", "-i", master, "-c", "copy", "video_test.mp4")
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("download interrupted: %w", ctx.Err())
		}
		return fmt.Errorf("ffmpeg failed: %w", err)
	}
	fmt.Println("Finish")
	return nil
}
