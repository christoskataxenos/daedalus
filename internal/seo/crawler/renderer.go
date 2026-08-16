package crawler

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
)

func RenderPage(targetURL string) (string, error) {
	var html string
	err := rod.Try(func() {
		browser := rod.New().Timeout(30 * time.Second).MustConnect()
		defer browser.MustClose()

		page := browser.MustPage(targetURL)
		page.MustWaitLoad().MustWaitStable()
		html = page.MustHTML()
	})

	if err != nil {
		return "", fmt.Errorf("failed to render page with JS: %w", err)
	}

	return html, nil
}
