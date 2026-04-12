package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

var (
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

func resolveChromeExecutable() (string, error) {
	if v := strings.TrimSpace(os.Getenv("PDF_CHROME_PATH")); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v, nil
		}
	}

	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "chrome", "msedge"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}

	programFiles := []string{
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
	}
	for _, base := range programFiles {
		base = strings.TrimSpace(base)
		if base == "" {
			continue
		}
		for _, rel := range []string{
			filepath.Join("Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join("Microsoft", "Edge", "Application", "msedge.exe"),
		} {
			candidate := filepath.Join(base, rel)
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}
	}

	if localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localAppData != "" {
		for _, rel := range []string{
			filepath.Join("Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join("Microsoft", "Edge", "Application", "msedge.exe"),
		} {
			candidate := filepath.Join(localAppData, rel)
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}
	}

	return "", errors.New("chrome/chromium not found")
}

func resolvePDFChromeTimeout() time.Duration {
	const defaultSeconds = 120
	seconds := defaultSeconds
	if v := strings.TrimSpace(os.Getenv("PDF_CHROME_TIMEOUT_SECONDS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n < 30 {
				n = 30
			}
			if n > 300 {
				n = 300
			}
			seconds = n
		}
	}
	return time.Duration(seconds) * time.Second
}

func resolveChromeUserDataRoot() (string, error) {
	root := strings.TrimSpace(os.Getenv("PDF_CHROME_USER_DATA_DIR"))
	if root == "" {
		// Keep Chrome profile/cache inside project workspace to avoid permission
		// issues from system-level profile/crash directories.
		root = filepath.Join(".", "storage", "chrome-profile")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	return filepath.Abs(root)
}

func renderPDFBytes(ctx context.Context, html string, chromePath string, userDataDir string) ([]byte, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chromePath),
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-crash-reporter", true),
		chromedp.Flag("disable-breakpad", true),
		chromedp.Flag("user-data-dir", userDataDir),
		chromedp.Flag("crash-dumps-dir", filepath.Join(userDataDir, "crash-dumps")),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	var pdf []byte
	if err := chromedp.Run(browserCtx,
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			frameTree, err := page.GetFrameTree().Do(ctx)
			if err != nil {
				return fmt.Errorf("get frame tree failed: %w", err)
			}
			if frameTree == nil || frameTree.Frame == nil {
				return errors.New("empty frame tree")
			}
			if err := page.SetDocumentContent(frameTree.Frame.ID, html).Do(ctx); err != nil {
				return fmt.Errorf("set document content failed: %w", err)
			}
			return nil
		}),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(350*time.Millisecond),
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
				return fmt.Errorf("print to PDF failed: %w", err)
			}
			pdf = buf
			return nil
		}),
	); err != nil {
		return nil, err
	}

	if len(pdf) == 0 {
		return nil, errors.New("empty PDF content")
	}
	return pdf, nil
}

func shouldRetryPDFRender(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "context canceled") ||
		strings.Contains(msg, "target closed") ||
		strings.Contains(msg, "browser disconnected") ||
		strings.Contains(msg, "chrome failed to start")
}

func RenderPDFWithChrome(html string) ([]byte, error) {
	chromePath, err := resolveChromeExecutable()
	if err != nil {
		return nil, fmt.Errorf("chrome browser initialization failed: %w", err)
	}

	userDataRoot, err := resolveChromeUserDataRoot()
	if err != nil {
		return nil, fmt.Errorf("prepare chrome user data root failed: %w", err)
	}
	userDataDir, err := os.MkdirTemp(userDataRoot, "session-")
	if err != nil {
		return nil, fmt.Errorf("create chrome user data dir failed: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(userDataDir)
	}()

	timeout := resolvePDFChromeTimeout()

	waitCtx, waitCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer waitCancel()
	if err := acquirePDFConcurrency(waitCtx); err != nil {
		return nil, fmt.Errorf("acquire PDF concurrency failed: %w", err)
	}
	defer releasePDFConcurrency()

	renderCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	maxAttempts := 2
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pdf, runErr := renderPDFBytes(renderCtx, html, chromePath, userDataDir)
		if runErr == nil {
			return pdf, nil
		}

		lastErr = runErr
		log.Printf(
			"RenderPDFWithChrome: attempt=%d/%d chrome=%s user_data_dir=%s timeout=%s err=%v",
			attempt, maxAttempts, chromePath, userDataDir, timeout, runErr,
		)

		if attempt == maxAttempts || !shouldRetryPDFRender(runErr) {
			break
		}
	}
	return nil, fmt.Errorf("PDF rendering failed: %w", lastErr)
}
