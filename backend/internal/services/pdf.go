package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

var (
	chromeInitOnce       sync.Once
	chromeInitErr        error
	chromeBrowserCtx     context.Context
	chromeBrowserCancel  context.CancelFunc
	pdfConcurrencyOnce   sync.Once
	pdfConcurrencyTokens chan struct{}
)

func ensurePDFConcurrencyLimiter() {
	// Default low concurrency for stability; can be tuned via env.
	// Example: PDF_CHROME_CONCURRENCY=4
	limit := 2
	if v := strings.TrimSpace(os.Getenv("PDF_CHROME_CONCURRENCY")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 32 {
			limit = n
		}
	}
	pdfConcurrencyTokens = make(chan struct{}, limit)
}

func acquirePDFConcurrency(ctx context.Context) error {
	pdfConcurrencyOnce.Do(ensurePDFConcurrencyLimiter)
	select {
	case pdfConcurrencyTokens <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func releasePDFConcurrency() {
	select {
	case <-pdfConcurrencyTokens:
	default:
	}
}

func ensureChromeBrowser() error {
	chromeInitOnce.Do(func() {
		// Ensure a Chrome/Chromium exists. chromedp will fail anyway, but this gives a clearer error.
		if _, err := exec.LookPath("google-chrome"); err != nil {
			if _, err2 := exec.LookPath("chromium"); err2 != nil {
				if _, err3 := exec.LookPath("chromium-browser"); err3 != nil {
					chromeInitErr = errors.New("chrome/chromium not found")
					return
				}
			}
		}

		allocCtx, cancelAlloc := chromedp.NewExecAllocator(
			context.Background(),
			append(chromedp.DefaultExecAllocatorOptions[:],
				chromedp.Flag("headless", true),
				chromedp.Flag("disable-gpu", true),
				chromedp.Flag("no-sandbox", true),
				chromedp.Flag("disable-dev-shm-usage", true),
			)...,
		)

		ctx, cancelBrowser := chromedp.NewContext(allocCtx)

		// Warm up Chrome so the first export doesn't pay the full startup cost.
		warmCtx, warmCancel := context.WithTimeout(ctx, 15*time.Second)
		defer warmCancel()
		if err := chromedp.Run(warmCtx, chromedp.Navigate("about:blank")); err != nil {
			cancelBrowser()
			cancelAlloc()
			chromeInitErr = fmt.Errorf("chrome warmup failed: %w", err)
			return
		}

		// Keep allocator + browser alive for the process lifetime.
		// NOTE: We intentionally do not cancel allocCtx; process exit will clean it up.
		_ = cancelAlloc
		chromeBrowserCtx = ctx
		chromeBrowserCancel = cancelBrowser
	})
	return chromeInitErr
}

func RenderPDFWithChrome(html string) ([]byte, error) {
	if err := ensureChromeBrowser(); err != nil {
		return nil, err
	}

	// Limit concurrent PDF exports for stability.
	waitCtx, waitCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer waitCancel()
	if err := acquirePDFConcurrency(waitCtx); err != nil {
		return nil, err
	}
	defer releasePDFConcurrency()

	// Create a new tab context per export while reusing the same Chrome process.
	ctx, cancel := chromedp.NewContext(chromeBrowserCtx)
	defer cancel()

	ctx, cancel2 := context.WithTimeout(ctx, 30*time.Second)
	defer cancel2()

	dataURL := "data:text/html," + url.PathEscape(html)

	var pdf []byte
	if err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.ActionFunc(func(ctx context.Context) error {
			buf, _, err := page.PrintToPDF().
				WithPrintBackground(true).
				WithPaperWidth(8.27). // A4 in inches
				WithPaperHeight(11.69).
				WithMarginTop(0.0).
				WithMarginBottom(0.0).
				WithMarginLeft(0.0).
				WithMarginRight(0.0).
				Do(ctx)
			if err != nil {
				return err
			}
			pdf = buf
			return nil
		}),
	); err != nil {
		return nil, err
	}

	return pdf, nil
}
