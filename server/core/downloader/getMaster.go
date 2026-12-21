package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	core "server/server/core"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

func GetMaster(episode downloader, cfg core.Conf) error {
	page := episode.Url
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("disable-features", "IsolateOrigins,site-per-process"),
		chromedp.Flag("autoplay-policy", "no-user-gesture-required"),
	)
	actx, c1 := chromedp.NewExecAllocator(context.Background(), opts...)
	defer c1()
	ctx, c2 := chromedp.NewContext(actx)
	defer c2()
	found := make(chan string, 1)
	if err := chromedp.Listen(ctx, func(ev any) {
		if e, ok := ev.(*network.EventRequestWillBeSent); ok &&
			strings.Contains(e.Request.URL, "master.m3u8") {  // target with name master.m3u8
			select {
			case found <- e.Request.URL:
			default:
			}
		}
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Error network : %v\n", err)
		return err
	}
	ctx, c3 := context.WithTimeout(ctx, 60*time.Second)
	defer c3()
	taskDone := make(chan error, 1)
	go func() {							//function for lauch video
		taskDone <- chromedp.Do(ctx,
			chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
				_, err := cdp.Call(ctx, target, network.Enable, network.EnableParams{})
				return err
			}),
			chromedp.Navigate(page),
			chromedp.Sleep(3*time.Second),
			chromedp.Click(chromedp.CSS("video, .play, body")),
		)
	}()
	for {
		select {
		case u := <-found:
			fmt.Println("m3u8:", u)
			c3()
			if taskDone != nil {
				if err := <-taskDone; err != nil && !errors.Is(err, context.Canceled) {
					return fmt.Errorf("error navigation : %w", err)
				}
			}
			DownloadFile(u, episode, cfg)
			return nil
		case err := <-taskDone:
			taskDone = nil
			if err != nil && !errors.Is(err, context.Canceled) {
				return fmt.Errorf("error navigation : %w", err)
			}
		case <-ctx.Done():
			fmt.Println("No m3u8 detected")
			if taskDone != nil {
				if err := <-taskDone; err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					return fmt.Errorf("error navigation : %w", err)
				}
			}
			return nil
		}
	}
}
