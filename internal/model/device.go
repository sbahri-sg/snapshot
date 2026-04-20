package model

type DeviceCategory string

const (
	CategoryDesktop DeviceCategory = "desktop"
	CategoryMobile  DeviceCategory = "mobile"
	CategoryTablet  DeviceCategory = "tablet"
)

type DeviceProfile struct {
	Name      string         `json:"name"`
	Category  DeviceCategory `json:"category"`
	Width     int            `json:"width"`
	Height    int            `json:"height"`
	DPR       float64        `json:"dpr"`
	UserAgent string         `json:"user_agent"`
	Mobile    bool           `json:"mobile"`
}

var Devices = map[string]DeviceProfile{
	// ==================== DESKTOP ====================
	"desktop_1080p": {
		Name: "Desktop 1080p", Category: CategoryDesktop, Width: 1920, Height: 1080, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
	"desktop_1440p": {
		Name: "Desktop 1440p", Category: CategoryDesktop, Width: 2560, Height: 1440, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
	"desktop_4k": {
		Name: "Desktop 4K", Category: CategoryDesktop, Width: 3840, Height: 2160, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
	"desktop_720p": {
		Name: "Desktop 720p", Category: CategoryDesktop, Width: 1280, Height: 720, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
	"macbook_air_13": {
		Name: "MacBook Air 13\"", Category: CategoryDesktop, Width: 1470, Height: 956, DPR: 2, Mobile: false,
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	},
	"macbook_pro_14": {
		Name: "MacBook Pro 14\"", Category: CategoryDesktop, Width: 1512, Height: 982, DPR: 2, Mobile: false,
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	},
	"macbook_pro_16": {
		Name: "MacBook Pro 16\"", Category: CategoryDesktop, Width: 1728, Height: 1117, DPR: 2, Mobile: false,
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	},
	"imac_24": {
		Name: "iMac 24\"", Category: CategoryDesktop, Width: 2240, Height: 1260, DPR: 2, Mobile: false,
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	},
	"chromebook": {
		Name: "Chromebook", Category: CategoryDesktop, Width: 1366, Height: 768, DPR: 1, Mobile: false,
		UserAgent: "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},

	// ==================== MOBILE ====================
	"iphone_15": {
		Name: "iPhone 15", Category: CategoryMobile, Width: 393, Height: 852, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"iphone_15_pro": {
		Name: "iPhone 15 Pro", Category: CategoryMobile, Width: 393, Height: 852, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"iphone_15_pro_max": {
		Name: "iPhone 15 Pro Max", Category: CategoryMobile, Width: 430, Height: 932, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"iphone_16": {
		Name: "iPhone 16", Category: CategoryMobile, Width: 393, Height: 852, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1",
	},
	"iphone_16_pro_max": {
		Name: "iPhone 16 Pro Max", Category: CategoryMobile, Width: 440, Height: 956, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1",
	},
	"iphone_se": {
		Name: "iPhone SE", Category: CategoryMobile, Width: 375, Height: 667, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"pixel_8": {
		Name: "Pixel 8", Category: CategoryMobile, Width: 412, Height: 915, DPR: 2.625, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"pixel_8_pro": {
		Name: "Pixel 8 Pro", Category: CategoryMobile, Width: 448, Height: 998, DPR: 2.625, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"pixel_9": {
		Name: "Pixel 9", Category: CategoryMobile, Width: 412, Height: 915, DPR: 2.625, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"samsung_s24_ultra": {
		Name: "Samsung Galaxy S24 Ultra", Category: CategoryMobile, Width: 412, Height: 915, DPR: 3.5, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"samsung_s24": {
		Name: "Samsung Galaxy S24", Category: CategoryMobile, Width: 360, Height: 780, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; SM-S921B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"samsung_a54": {
		Name: "Samsung Galaxy A54", Category: CategoryMobile, Width: 412, Height: 915, DPR: 2.625, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; SM-A546B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"oneplus_12": {
		Name: "OnePlus 12", Category: CategoryMobile, Width: 412, Height: 915, DPR: 3.5, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; CPH2583) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},
	"xiaomi_14": {
		Name: "Xiaomi 14", Category: CategoryMobile, Width: 393, Height: 873, DPR: 3, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; 23127PN0CC) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	},

	// ==================== TABLET ====================
	"ipad_pro_13": {
		Name: "iPad Pro 13\"", Category: CategoryTablet, Width: 1024, Height: 1366, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"ipad_pro_11": {
		Name: "iPad Pro 11\"", Category: CategoryTablet, Width: 834, Height: 1194, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"ipad_air": {
		Name: "iPad Air", Category: CategoryTablet, Width: 820, Height: 1180, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"ipad_gen_10": {
		Name: "iPad 10th Gen", Category: CategoryTablet, Width: 820, Height: 1180, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"ipad_mini": {
		Name: "iPad Mini", Category: CategoryTablet, Width: 768, Height: 1024, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	},
	"samsung_tab_s9_ultra": {
		Name: "Samsung Galaxy Tab S9 Ultra", Category: CategoryTablet, Width: 1848, Height: 2960, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; SM-X910) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
	"samsung_tab_s9": {
		Name: "Samsung Galaxy Tab S9", Category: CategoryTablet, Width: 1600, Height: 2560, DPR: 2, Mobile: true,
		UserAgent: "Mozilla/5.0 (Linux; Android 14; SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
	"surface_pro_9": {
		Name: "Surface Pro 9", Category: CategoryTablet, Width: 1368, Height: 912, DPR: 2, Mobile: false,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	},
}

func GetDevice(name string) (DeviceProfile, bool) {
	d, ok := Devices[name]
	return d, ok
}

func ListDevices() map[string][]DeviceProfile {
	result := map[string][]DeviceProfile{
		"desktop": {},
		"mobile":  {},
		"tablet":  {},
	}
	for _, d := range Devices {
		result[string(d.Category)] = append(result[string(d.Category)], d)
	}
	return result
}

func ListDeviceNames() []string {
	names := make([]string, 0, len(Devices))
	for k := range Devices {
		names = append(names, k)
	}
	return names
}
