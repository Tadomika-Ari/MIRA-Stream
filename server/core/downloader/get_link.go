package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

func Get_link() error {
	page := "https://ansembed.net/embed-g4vqgsfnxse2.html"

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		// pour voir aussi les requêtes faites depuis l'iframe cross-origin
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
			strings.Contains(e.Request.URL, "master.m3u8") {
			select {
			case found <- e.Request.URL:
			default:
			}
		}
	}); err != nil {
		fmt.Fprintf(os.Stderr, "impossible d’écouter les requêtes réseau : %v\n", err)
		return err
	}

	ctx, c3 := context.WithTimeout(ctx, 60*time.Second)
	defer c3()

	taskDone := make(chan error, 1)
	go func() {
		taskDone <- chromedp.Do(ctx,
			chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
				_, err := cdp.Call(ctx, target, network.Enable, network.EnableParams{})
				return err
			}),
			chromedp.Navigate(page),
			chromedp.Sleep(3*time.Second),
			chromedp.Click(chromedp.CSS("video, .play, body")), // lance la lecture si besoin
		)
	}()
	for {
		select {
		case u := <-found:
			fmt.Println("m3u8:", u)
			// La détection suffit : arrêter les actions Chrome et attendre leur fin.
			c3()
			if taskDone != nil {
				if err := <-taskDone; err != nil && !errors.Is(err, context.Canceled) {
					return fmt.Errorf("erreur pendant la navigation : %w", err)
				}
			}
			return nil
		case err := <-taskDone:
			taskDone = nil // Les actions sont terminées ; on attend encore l’URL ou le timeout.
			if err != nil && !errors.Is(err, context.Canceled) {
				return fmt.Errorf("erreur pendant la navigation : %w", err)
			}
		case <-ctx.Done():
			fmt.Println("aucun m3u8 détecté")
			if taskDone != nil {
				if err := <-taskDone; err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					return fmt.Errorf("erreur pendant la navigation : %w", err)
				}
			}
			return nil
		}
	}
}
