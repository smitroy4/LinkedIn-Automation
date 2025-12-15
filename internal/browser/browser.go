package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

type Browser struct {
	Rod *rod.Browser
}

func New(headless bool) (*Browser, error) {
	// IMPORTANT:
	// Explicitly point to Google Chrome binary
	l := launcher.New().
		Bin(`C:\Program Files\Google\Chrome\Application\chrome.exe`).
		Headless(headless).
		Leakless(false) // prevents auto-kill on exit (important on Windows)

	// Launch Chrome
	url, err := l.Launch()
	if err != nil {
		return nil, err
	}

	// Connect Rod to Chrome
	browser := rod.New().ControlURL(url)
	if err := browser.Connect(); err != nil {
		return nil, err
	}

	return &Browser{
		Rod: browser,
	}, nil
}

func (b *Browser) Close() {
	// Graceful shutdown
	_ = b.Rod.Close()
}
