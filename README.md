# 📸 emisell-snapshot-lite

**Single-file Screenshot API** — just Go + Rod. No database, no Redis, no queue, no storage service.

One binary. One command. Screenshots in milliseconds.

## 🚀 Quick Start

```bash
# Build
go build -o snapshot-lite .

# Run
./snapshot-lite

# Take a screenshot
curl -o screenshot.png "http://localhost:3100/v1/screenshot?url=https://github.com&response=image"
```

That's it. No setup, no config, no Docker needed.

## ⚡ Features

- **Single binary** — one file, ~15MB compiled
- **Zero dependencies** — no database, no Redis, no storage service
- **Sync response** — screenshot returned directly (image or base64 JSON)
- **24 device profiles** — Desktop, Mobile, Tablet
- **Smart wait** — `networkidle0`, `domcontentloaded`, CSS selector
- **Browser pool** — reusable Chromium instances
- **Optional API key** — set `API_KEY` env var to enable auth

## 📡 API

### Health Check

```
GET /health
```

### List Devices

```
GET /v1/devices
```

### Take Screenshot

```
GET  /v1/screenshot?url=...&device=...&response=image
POST /v1/screenshot  (JSON body)
```

**Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `url` | string | *required* | URL to capture |
| `width` | int | 1280 | Viewport width |
| `height` | int | 720 | Viewport height |
| `format` | string | `png` | `png` or `jpeg` |
| `quality` | int | 85 | JPEG quality (1-100) |
| `full_page` | bool | false | Capture full scrollable page |
| `device` | string | — | Device profile name |
| `wait_until` | string | `load` | `load`, `domcontentloaded`, `networkidle0`, `networkidle2` |
| `wait_for` | string | — | CSS selector to wait for |
| `delay_ms` | int | 0 | Extra delay after load (ms) |
| `response` | string | `json` | `json` (base64) or `image` (direct binary) |

### Response Modes

**`response=image`** — Returns the image directly:
```bash
curl -o shot.png "http://localhost:3100/v1/screenshot?url=example.com&response=image"
```

**`response=json`** (default) — Returns metadata + base64:
```json
{
  "url": "https://example.com",
  "image": "data:image/png;base64,iVBOR...",
  "format": "png",
  "width": 1280,
  "height": 720,
  "file_size": 45231,
  "duration_ms": 342,
  "device": "desktop_1080p",
  "full_page": false
}
```

## ⚙️ Configuration

All via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3100` | Server port |
| `POOL_SIZE` | `3` | Browser pool size |
| `API_KEY` | *(empty)* | Set to enable API key auth |

```bash
# With auth
API_KEY=my-secret-key ./snapshot-lite

# Custom port and pool
PORT=8080 POOL_SIZE=5 ./snapshot-lite
```

## 💡 React/SPA Tips

```bash
# Wait for network idle + extra delay
curl -o shot.png "http://localhost:3100/v1/screenshot?url=https://my-react-app.com&wait_until=networkidle0&delay_ms=2000&response=image"

# Wait for specific element
curl -X POST http://localhost:3100/v1/screenshot \
  -H "Content-Type: application/json" \
  -d '{"url":"https://my-react-app.com","wait_until":"networkidle0","wait_for":"#root > div","response":"image"}'
```

## 🔧 Requirements

- Go 1.23+
- Google Chrome or Chromium

## 📄 License

MIT — [Emisell](https://emisell.com)
