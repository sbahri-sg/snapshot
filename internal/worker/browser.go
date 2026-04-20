package worker

import (
	"fmt"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/emisell/emisell-snapshot/internal/model"
)

type BrowserPool struct {
	browsers []*rod.Browser
	mu       sync.Mutex
	index    int
}

func NewBrowserPool(size int) (*BrowserPool, error) {
	pool := &BrowserPool{
		browsers: make([]*rod.Browser, size),
	}

	for i := 0; i < size; i++ {
		path, _ := launcher.LookPath()
		u := launcher.New().Bin(path).
			Headless(true).
			Set("disable-gpu").
			Set("no-sandbox").
			Set("disable-dev-shm-usage").
			MustLaunch()

		browser := rod.New().ControlURL(u).MustConnect()
		pool.browsers[i] = browser
	}

	return pool, nil
}

func (p *BrowserPool) Get() *rod.Browser {
	p.mu.Lock()
	defer p.mu.Unlock()
	b := p.browsers[p.index]
	p.index = (p.index + 1) % len(p.browsers)
	return b
}

func (p *BrowserPool) Close() {
	for _, b := range p.browsers {
		b.Close()
	}
}

type CaptureOptions struct {
	URL       string
	Width     int
	Height    int
	DPR       float64
	FullPage  bool
	Format    string
	Quality   int
	Device    string
	WaitUntil string // navigation event: load, domcontentloaded, networkidle0, networkidle2
	WaitFor   string // CSS selector to wait for
	DelayMs   int
	Mobile    bool
	UA        string
}

func (p *BrowserPool) Capture(opts CaptureOptions) ([]byte, int, error) {
	start := time.Now()
	browser := p.Get()

	page := browser.MustPage("")
	defer page.Close()

	width := opts.Width
	height := opts.Height
	dpr := opts.DPR
	if dpr == 0 {
		dpr = 1
	}
	if width == 0 {
		width = 1280
	}
	if height == 0 {
		height = 720
	}

	// Apply device profile
	if opts.Device != "" {
		if device, ok := model.GetDevice(opts.Device); ok {
			width = device.Width
			height = device.Height
			dpr = device.DPR
			opts.Mobile = device.Mobile
			opts.UA = device.UserAgent
		}
	}

	// Set viewport
	page.MustSetViewport(width, height, dpr, opts.Mobile)

	// Set user agent
	if opts.UA != "" {
		page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{
			UserAgent: opts.UA,
		})
	}

	// Navigate
	err := page.Navigate(opts.URL)
	if err != nil {
		return nil, 0, fmt.Errorf("navigation failed: %w", err)
	}

	// Wait strategy (wait_until)
	switch opts.WaitUntil {
	case "networkidle0", "networkidle":
		page.MustWaitIdle()
	case "networkidle2":
		page.MustWaitIdle()
	case "domcontentloaded":
		page.MustWaitDOMStable()
	case "load":
		page.MustWaitLoad()
	default:
		page.MustWaitLoad()
	}

	// Wait for CSS selector (wait_for)
	if opts.WaitFor != "" {
		page.MustElement(opts.WaitFor)
	}

	// Additional delay
	if opts.DelayMs > 0 {
		time.Sleep(time.Duration(opts.DelayMs) * time.Millisecond)
	}

	// Determine format
	format := proto.PageCaptureScreenshotFormatPng
	if opts.Format == "jpeg" {
		format = proto.PageCaptureScreenshotFormatJpeg
	}

	quality := opts.Quality
	if quality == 0 {
		quality = 85
	}

	// Capture
	var imgData []byte
	imgData, err = page.Screenshot(opts.FullPage, &proto.PageCaptureScreenshot{
		Format:  format,
		Quality: &quality,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("screenshot failed: %w", err)
	}

	duration := int(time.Since(start).Milliseconds())
	return imgData, duration, nil
}
