package model

type DeviceProfile struct {
	Name      string  `json:"name"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	DPR       float64 `json:"dpr"`
	UserAgent string  `json:"user_agent"`
	Mobile    bool    `json:"mobile"`
}

var Devices = map[string]DeviceProfile{
	"iphone_15": {
		Name: "iPhone 15", Width: 393, Height: 852, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	},
	"iphone_15_pro_max": {
		Name: "iPhone 15 Pro Max", Width: 430, Height: 932, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	},
	"ipad_pro_13": {
		Name: "iPad Pro 13", Width: 1024, Height: 1366, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	},
	"ipad_gen_10": {
		Name: "iPad 10th Gen", Width: 820, Height: 1180, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	},
	"pixel_8": {
		Name: "Pixel 8", Width: 412, Height: 915, DPR: 2.625, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
	},
	"pixel_8_pro": {
		Name: "Pixel 8 Pro", Width: 448, Height: 998, DPR: 2.625, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
	},
	"samsung_s24_ultra": {
		Name: "Samsung Galaxy S24 Ultra", Width: 412, Height: 915, DPR: 3.5, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
	},
	"macbook_pro_16": {
		Name: "MacBook Pro 16", Width: 1728, Height: 1117, DPR: 2, Mobile: false,
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	},
	"desktop_1080p": {
		Name: "Desktop 1080p", Width: 1920, Height: 1080, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	},
	"desktop_1440p": {
		Name: "Desktop 1440p", Width: 2560, Height: 1440, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	},
	"desktop_4k": {
		Name: "Desktop 4K", Width: 3840, Height: 2160, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	},
}

func GetDevice(name string) (DeviceProfile, bool) {
	d, ok := Devices[name]
	return d, ok
}

func ListDevices() []string {
	names := make([]string, 0, len(Devices))
	for k := range Devices {
		names = append(names, k)
	}
	return names
}
