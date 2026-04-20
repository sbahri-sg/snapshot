package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/gofiber/fiber/v3"
)

// ============================================================
// emisell-snapshot-lite
// Simple Screenshot API — just Go + Rod, no database needed
// ============================================================

var (
	browserPool []*rod.Browser
	poolMu      sync.Mutex
	poolIndex   int
)

// Device profiles
type Device struct {
	Name   string  `json:"name"`
	Cat    string  `json:"category"`
	W      int     `json:"width"`
	H      int     `json:"height"`
	DPR    float64 `json:"dpr"`
	UA     string  `json:"user_agent"`
	Mobile bool    `json:"mobile"`
}

var devices = map[string]Device{
	// Desktop
	"desktop_720p":    {Name: "Desktop 720p", Cat: "desktop", W: 1280, H: 720, DPR: 1, Mobile: false, UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
	"desktop_1080p":   {Name: "Desktop 1080p", Cat: "desktop", W: 1920, H: 1080, DPR: 1, Mobile: false, UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
	"desktop_1440p":   {Name: "Desktop 1440p", Cat: "desktop", W: 2560, H: 1440, DPR: 1, Mobile: false, UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
	"desktop_4k":      {Name: "Desktop 4K", Cat: "desktop", W: 3840, H: 2160, DPR: 1, Mobile: false, UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
	"macbook_air_13":  {Name: "MacBook Air 13\"", Cat: "desktop", W: 1470, H: 956, DPR: 2, Mobile: false, UA: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15"},
	"macbook_pro_14":  {Name: "MacBook Pro 14\"", Cat: "desktop", W: 1512, H: 982, DPR: 2, Mobile: false, UA: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15"},
	"macbook_pro_16":  {Name: "MacBook Pro 16\"", Cat: "desktop", W: 1728, H: 1117, DPR: 2, Mobile: false, UA: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15"},
	"imac_24":         {Name: "iMac 24\"", Cat: "desktop", W: 2240, H: 1260, DPR: 2, Mobile: false, UA: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15"},
	"chromebook":      {Name: "Chromebook", Cat: "desktop", W: 1366, H: 768, DPR: 1, Mobile: false, UA: "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
	// Mobile
	"iphone_se":          {Name: "iPhone SE", Cat: "mobile", W: 375, H: 667, DPR: 2, Mobile: true, UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"iphone_15":          {Name: "iPhone 15", Cat: "mobile", W: 393, H: 852, DPR: 3, Mobile: true, UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"iphone_15_pro_max":  {Name: "iPhone 15 Pro Max", Cat: "mobile", W: 430, H: 932, DPR: 3, Mobile: true, UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"iphone_16_pro_max":  {Name: "iPhone 16 Pro Max", Cat: "mobile", W: 440, H: 956, DPR: 3, Mobile: true, UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1"},
	"pixel_8":            {Name: "Pixel 8", Cat: "mobile", W: 412, H: 915, DPR: 2.625, Mobile: true, UA: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36"},
	"pixel_9":            {Name: "Pixel 9", Cat: "mobile", W: 412, H: 915, DPR: 2.625, Mobile: true, UA: "Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36"},
	"samsung_s24_ultra":  {Name: "Galaxy S24 Ultra", Cat: "mobile", W: 412, H: 915, DPR: 3.5, Mobile: true, UA: "Mozilla/5.0 (Linux; Android 14; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36"},
	"samsung_s24":        {Name: "Galaxy S24", Cat: "mobile", W: 360, H: 780, DPR: 3, Mobile: true, UA: "Mozilla/5.0 (Linux; Android 14; SM-S921B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36"},
	"xiaomi_14":          {Name: "Xiaomi 14", Cat: "mobile", W: 393, H: 873, DPR: 3, Mobile: true, UA: "Mozilla/5.0 (Linux; Android 14; 23127PN0CC) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36"},
	// Tablet
	"ipad_pro_13":         {Name: "iPad Pro 13\"", Cat: "tablet", W: 1024, H: 1366, DPR: 2, Mobile: true, UA: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"ipad_pro_11":         {Name: "iPad Pro 11\"", Cat: "tablet", W: 834, H: 1194, DPR: 2, Mobile: true, UA: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"ipad_air":            {Name: "iPad Air", Cat: "tablet", W: 820, H: 1180, DPR: 2, Mobile: true, UA: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"ipad_mini":           {Name: "iPad Mini", Cat: "tablet", W: 768, H: 1024, DPR: 2, Mobile: true, UA: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"},
	"samsung_tab_s9":      {Name: "Galaxy Tab S9", Cat: "tablet", W: 1600, H: 2560, DPR: 2, Mobile: true, UA: "Mozilla/5.0 (Linux; Android 14; SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
	"surface_pro_9":       {Name: "Surface Pro 9", Cat: "tablet", W: 1368, H: 912, DPR: 2, Mobile: false, UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"},
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func initBrowserPool(size int) {
	browserPool = make([]*rod.Browser, size)
	for i := 0; i < size; i++ {
		path, _ := launcher.LookPath()
		u := launcher.New().Bin(path).
			Headless(true).
			Set("disable-gpu").
			Set("no-sandbox").
			Set("disable-dev-shm-usage").
			MustLaunch()
		browserPool[i] = rod.New().ControlURL(u).MustConnect()
	}
	log.Printf("Browser pool initialized: %d instances", size)
}

func getBrowser() *rod.Browser {
	poolMu.Lock()
	defer poolMu.Unlock()
	b := browserPool[poolIndex]
	poolIndex = (poolIndex + 1) % len(browserPool)
	return b
}

func capture(url string, width, height int, dpr float64, mobile bool, ua, format, waitUntil, waitFor string, fullPage bool, quality, delayMs int) ([]byte, int, error) {
	start := time.Now()
	browser := getBrowser()

	page := browser.MustPage("")
	defer page.Close()

	if dpr == 0 {
		dpr = 1
	}
	if width == 0 {
		width = 1280
	}
	if height == 0 {
		height = 720
	}

	page.MustSetViewport(width, height, dpr, mobile)

	if ua != "" {
		page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{UserAgent: ua})
	}

	if err := page.Navigate(url); err != nil {
		return nil, 0, fmt.Errorf("navigation failed: %w", err)
	}

	// Wait strategy
	switch waitUntil {
	case "networkidle0", "networkidle":
		page.MustWaitIdle()
	case "networkidle2":
		page.MustWaitIdle()
	case "domcontentloaded":
		page.MustWaitDOMStable()
	default:
		page.MustWaitLoad()
	}

	// Wait for CSS selector
	if waitFor != "" {
		page.MustElement(waitFor)
	}

	// Delay
	if delayMs > 0 {
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}

	// Format
	f := proto.PageCaptureScreenshotFormatPng
	if format == "jpeg" {
		f = proto.PageCaptureScreenshotFormatJpeg
	}
	if quality == 0 {
		quality = 85
	}

	imgData, err := page.Screenshot(fullPage, &proto.PageCaptureScreenshot{
		Format:  f,
		Quality: &quality,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("screenshot failed: %w", err)
	}

	return imgData, int(time.Since(start).Milliseconds()), nil
}

func main() {
	port := getEnv("PORT", "3100")
	poolSize, _ := strconv.Atoi(getEnv("POOL_SIZE", "3"))
	apiKey := getEnv("API_KEY", "") // empty = no auth

	initBrowserPool(poolSize)

	app := fiber.New(fiber.Config{AppName: "emisell-snapshot-lite"})

	// Health
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "emisell-snapshot-lite"})
	})

	// Devices
	app.Get("/v1/devices", func(c fiber.Ctx) error {
		grouped := map[string][]Device{"desktop": {}, "mobile": {}, "tablet": {}}
		for _, d := range devices {
			grouped[d.Cat] = append(grouped[d.Cat], d)
		}
		return c.JSON(fiber.Map{"devices": grouped, "total": len(devices)})
	})

	// Screenshot
	app.All("/v1/screenshot", func(c fiber.Ctx) error {
		// Auth (optional)
		if apiKey != "" {
			key := c.Get("X-API-Key")
			if key == "" {
				key = c.Query("api_key")
			}
			if key != apiKey {
				return c.Status(401).JSON(fiber.Map{"error": "invalid or missing API key"})
			}
		}

		// Parse params (JSON body or query)
		url := c.Query("url")
		device := c.Query("device")
		format := c.Query("format", "png")
		waitUntil := c.Query("wait_until", "load")
		waitFor := c.Query("wait_for")
		fullPage := c.Query("full_page") == "true"
		width, _ := strconv.Atoi(c.Query("width", "1280"))
		height, _ := strconv.Atoi(c.Query("height", "720"))
		quality, _ := strconv.Atoi(c.Query("quality", "85"))
		delayMs, _ := strconv.Atoi(c.Query("delay_ms", "0"))
		response := c.Query("response", "json")

		// JSON body override
		if c.Method() == "POST" {
			var body struct {
				URL       string `json:"url"`
				Device    string `json:"device"`
				Format    string `json:"format"`
				WaitUntil string `json:"wait_until"`
				WaitFor   string `json:"wait_for"`
				FullPage  bool   `json:"full_page"`
				Width     int    `json:"width"`
				Height    int    `json:"height"`
				Quality   int    `json:"quality"`
				DelayMs   int    `json:"delay_ms"`
				Response  string `json:"response"`
			}
			if err := c.Bind().JSON(&body); err == nil {
				if body.URL != "" {
					url = body.URL
				}
				if body.Device != "" {
					device = body.Device
				}
				if body.Format != "" {
					format = body.Format
				}
				if body.WaitUntil != "" {
					waitUntil = body.WaitUntil
				}
				if body.WaitFor != "" {
					waitFor = body.WaitFor
				}
				if body.FullPage {
					fullPage = true
				}
				if body.Width > 0 {
					width = body.Width
				}
				if body.Height > 0 {
					height = body.Height
				}
				if body.Quality > 0 {
					quality = body.Quality
				}
				if body.DelayMs > 0 {
					delayMs = body.DelayMs
				}
				if body.Response != "" {
					response = body.Response
				}
			}
		}

		if url == "" {
			return c.Status(400).JSON(fiber.Map{"error": "url is required"})
		}

		// Ensure https
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "https://" + url
		}

		// Validate format
		if format != "png" && format != "jpeg" {
			return c.Status(400).JSON(fiber.Map{"error": "format must be 'png' or 'jpeg'"})
		}

		// Validate wait_until
		validWaits := map[string]bool{"load": true, "domcontentloaded": true, "networkidle0": true, "networkidle2": true}
		if !validWaits[waitUntil] {
			return c.Status(400).JSON(fiber.Map{"error": "invalid wait_until", "valid": []string{"load", "domcontentloaded", "networkidle0", "networkidle2"}})
		}

		// Apply device
		dpr := 1.0
		mobile := false
		ua := ""
		if device != "" {
			d, ok := devices[device]
			if !ok {
				names := make([]string, 0, len(devices))
				for k := range devices {
					names = append(names, k)
				}
				return c.Status(400).JSON(fiber.Map{"error": "unknown device", "devices": names})
			}
			width = d.W
			height = d.H
			dpr = d.DPR
			mobile = d.Mobile
			ua = d.UA
		}

		// Capture!
		imgData, durationMs, err := capture(url, width, height, dpr, mobile, ua, format, waitUntil, waitFor, fullPage, quality, delayMs)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		// Response
		if response == "redirect" || response == "image" {
			contentType := "image/png"
			if format == "jpeg" {
				contentType = "image/jpeg"
			}
			c.Set("Content-Type", contentType)
			c.Set("X-Duration-Ms", fmt.Sprintf("%d", durationMs))
			return c.Send(imgData)
		}

		// JSON response with base64
		contentType := "image/png"
		if format == "jpeg" {
			contentType = "image/jpeg"
		}
		return c.JSON(fiber.Map{
			"url":          url,
			"image":        "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(imgData),
			"format":       format,
			"width":        width,
			"height":       height,
			"file_size":    len(imgData),
			"duration_ms":  durationMs,
			"device":       device,
			"full_page":    fullPage,
		})
	})

	log.Printf("🚀 emisell-snapshot-lite starting on :%s (pool=%d, auth=%v)", port, poolSize, apiKey != "")
	log.Fatal(app.Listen("0.0.0.0:" + port))
}
