# 📸 emisell-snapshot

A high-performance, self-hosted Screenshot API built with **Go + Rod + Fiber**. Capture any website with a single API call — no browser management, no hassle.

## ✨ Features

- 🚀 **Fast** — Screenshots in < 1 second (avg 300-700ms)
- 📱 **31 Device Profiles** — Desktop, Mobile, Tablet emulation
- 🖼️ **Multiple Formats** — PNG, JPEG with quality control
- 📄 **Full Page Capture** — Entire scrollable page
- ⏳ **Smart Wait** — `networkidle0`, `domcontentloaded`, CSS selector wait
- 🔑 **API Key Auth** — Per-user authentication
- 📊 **Quota Management** — Usage tracking per user
- ⚡ **Rate Limiting** — Redis-based per-key rate limiting
- 🗄️ **S3 Storage** — MinIO/S3-compatible screenshot storage
- 🔄 **Async Queue** — Redis-backed job queue (Asynq)
- 🏊 **Browser Pool** — Reusable Chromium instances for performance
- 🐳 **Docker Ready** — One command infrastructure setup

## 🏗️ Architecture

```
┌──────────┐     ┌──────────────┐     ┌─────────────┐
│  Client  │────▶│  Fiber API   │────▶│  Asynq Queue│
│ (API Key)│◀────│  (port 3100) │     │  (Redis)    │
└──────────┘     └──────┬───────┘     └──────┬──────┘
                        │                     │
                 ┌──────┴───────┐     ┌──────┴──────┐
                 │  PostgreSQL  │     │ Worker Pool │
                 │  (Users,     │     │ (Rod+Chrome)│
                 │   Jobs)      │     └──────┬──────┘
                 └──────────────┘            │
                                      ┌──────┴──────┐
                                      │    MinIO    │
                                      │  (Storage)  │
                                      └─────────────┘
```

## 🚀 Quick Start

### Prerequisites

- Go 1.23+
- Docker & Docker Compose
- Google Chrome or Chromium

### 1. Clone & Setup

```bash
git clone git@github.com:sbahri-sg/snapshot.git
cd snapshot
cp .env.example .env
```

### 2. Configure `.env`

```env
# Server
API_PORT=3100
API_HOST=0.0.0.0

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=snapshot
DB_PASSWORD=snapshot_secret
DB_NAME=emisell_snapshot

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

# MinIO (S3-compatible storage)
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin123
MINIO_BUCKET=screenshots
MINIO_USE_SSL=false

# Worker
WORKER_CONCURRENCY=5
BROWSER_POOL_SIZE=5

# Rate Limiting
RATE_LIMIT_PER_MINUTE=30
```

### 3. Start Infrastructure

```bash
make infra
```

This starts PostgreSQL, Redis, and MinIO via Docker Compose.

### 4. Run Migrations

```bash
make migrate
```

### 5. Create a User (get API key)

```bash
make seed
```

Output:
```
✅ Test user created!
   Email:   admin@emisell.com
   API Key: es_xxxxxxxxxxxxxxxxxxxx
   Quota:   1000 screenshots
```

### 6. Start the API

```bash
make api
```

### 7. Start the Worker (separate terminal)

```bash
make worker
```

### 8. Take Your First Screenshot! 🎉

```bash
curl -X POST http://localhost:3100/v1/screenshots \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com", "device": "desktop_1080p"}'
```

## 📡 API Reference

### Health Check

```
GET /health
```

Response:
```json
{"status": "ok", "service": "emisell-snapshot", "version": "1.0.0"}
```

### List Devices

```
GET /v1/devices
```

Returns all 31 devices grouped by category (desktop, mobile, tablet).

### Take Screenshot

```
POST /v1/screenshots
GET  /v1/screenshots?url=...&device=...
```

**Headers:**
- `X-API-Key: YOUR_API_KEY` (required)
- `Content-Type: application/json` (for POST)

**Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `url` | string | *required* | URL to capture |
| `width` | int | 1280 | Viewport width (px) |
| `height` | int | 720 | Viewport height (px) |
| `format` | string | `png` | Output format: `png` or `jpeg` |
| `quality` | int | 85 | JPEG quality (1-100) |
| `full_page` | bool | false | Capture entire scrollable page |
| `device` | string | — | Device profile name (see `/v1/devices`) |
| `dpr` | int | 1 | Device pixel ratio |
| `wait_until` | string | `load` | Navigation event to wait for |
| `wait_for` | string | — | CSS selector to wait for before capture |
| `delay_ms` | int | 0 | Additional delay after page load (ms) |
| `response` | string | `json` | Response format: `json` or `redirect` |

**`wait_until` values:**

| Value | Description |
|-------|-------------|
| `load` | Wait for `window.onload` (default) |
| `domcontentloaded` | DOM ready, don't wait for images/css |
| `networkidle0` | No network requests for 500ms — **most accurate for SPAs** |
| `networkidle2` | Max 2 network requests for 500ms |

**Response (202 Accepted):**
```json
{
  "id": "uuid",
  "status": "pending",
  "url": "https://github.com",
  "created_at": "2026-04-20T11:00:00Z",
  "poll_url": "/v1/screenshots/uuid"
}
```

### Poll Screenshot Status

```
GET /v1/screenshots/:id
```

**Response (completed):**
```json
{
  "id": "uuid",
  "status": "completed",
  "url": "https://github.com",
  "file_url": "http://minio:9000/screenshots/user_id/job_id.png",
  "file_size": 320124,
  "duration_ms": 1243,
  "created_at": "2026-04-20T11:00:00Z"
}
```

**Status values:** `pending` → `processing` → `completed` / `failed`

## 📱 Device Profiles (31 total)

### Desktop (9)
| Key | Name | Resolution |
|-----|------|-----------|
| `desktop_720p` | Desktop 720p | 1280×720 |
| `desktop_1080p` | Desktop 1080p | 1920×1080 |
| `desktop_1440p` | Desktop 1440p | 2560×1440 |
| `desktop_4k` | Desktop 4K | 3840×2160 |
| `macbook_air_13` | MacBook Air 13" | 1470×956 @2x |
| `macbook_pro_14` | MacBook Pro 14" | 1512×982 @2x |
| `macbook_pro_16` | MacBook Pro 16" | 1728×1117 @2x |
| `imac_24` | iMac 24" | 2240×1260 @2x |
| `chromebook` | Chromebook | 1366×768 |

### Mobile (14)
| Key | Name | Resolution |
|-----|------|-----------|
| `iphone_se` | iPhone SE | 375×667 @2x |
| `iphone_15` | iPhone 15 | 393×852 @3x |
| `iphone_15_pro` | iPhone 15 Pro | 393×852 @3x |
| `iphone_15_pro_max` | iPhone 15 Pro Max | 430×932 @3x |
| `iphone_16` | iPhone 16 | 393×852 @3x |
| `iphone_16_pro_max` | iPhone 16 Pro Max | 440×956 @3x |
| `pixel_8` | Pixel 8 | 412×915 @2.6x |
| `pixel_8_pro` | Pixel 8 Pro | 448×998 @2.6x |
| `pixel_9` | Pixel 9 | 412×915 @2.6x |
| `samsung_s24` | Galaxy S24 | 360×780 @3x |
| `samsung_s24_ultra` | Galaxy S24 Ultra | 412×915 @3.5x |
| `samsung_a54` | Galaxy A54 | 412×915 @2.6x |
| `oneplus_12` | OnePlus 12 | 412×915 @3.5x |
| `xiaomi_14` | Xiaomi 14 | 393×873 @3x |

### Tablet (8)
| Key | Name | Resolution |
|-----|------|-----------|
| `ipad_mini` | iPad Mini | 768×1024 @2x |
| `ipad_air` | iPad Air | 820×1180 @2x |
| `ipad_gen_10` | iPad 10th Gen | 820×1180 @2x |
| `ipad_pro_11` | iPad Pro 11" | 834×1194 @2x |
| `ipad_pro_13` | iPad Pro 13" | 1024×1366 @2x |
| `samsung_tab_s9` | Galaxy Tab S9 | 1600×2560 @2x |
| `samsung_tab_s9_ultra` | Galaxy Tab S9 Ultra | 1848×2960 @2x |
| `surface_pro_9` | Surface Pro 9 | 1368×912 @2x |

## 💡 Tips for React/SPA Apps

React and other SPA frameworks render client-side. Use these settings for accurate screenshots:

```json
{
  "url": "https://your-react-app.com",
  "wait_until": "networkidle0",
  "delay_ms": 2000
}
```

Or wait for a specific element:

```json
{
  "url": "https://your-react-app.com",
  "wait_until": "networkidle0",
  "wait_for": "#root > div"
}
```

## 🛠️ Development

```bash
# Run everything
make dev

# Run tests
make test

# Build binaries
make build

# Clean up (removes Docker volumes)
make clean
```

## 📁 Project Structure

```
emisell-snapshot/
├── cmd/
│   ├── api/main.go              # API server
│   └── worker/main.go           # Screenshot worker
├── internal/
│   ├── config/config.go         # Configuration
│   ├── handler/                  # HTTP handlers
│   ├── middleware/               # Auth & rate limiting
│   ├── model/                    # Data models & devices
│   ├── repository/               # Database queries
│   ├── service/                  # Business logic
│   └── worker/                   # Browser pool & processor
├── migrations/                   # SQL migrations
├── scripts/                      # Utility scripts
├── docker-compose.yml
├── Makefile
└── .env.example
```

## 🔧 Tech Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.23 |
| Web Framework | Fiber v3 |
| Browser Engine | Rod (Chrome DevTools Protocol) |
| Database | PostgreSQL 16 |
| Queue | Asynq (Redis) |
| Storage | MinIO (S3-compatible) |
| Cache/Rate Limit | Redis 7 |

## 📄 License

MIT

## 👤 Author

[Emisell](https://emisell.com)
