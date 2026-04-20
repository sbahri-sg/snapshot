# emisell-snapshot Implementation Plan

**Goal:** Build a self-hosted Screenshot API service (clone of screenshotapi.com) using Go + Rod + Fiber that can handle high concurrent load.

**Architecture:** REST API (Fiber) → Redis Queue (Asynq) → Worker Pool (Rod + Chromium) → MinIO Storage. PostgreSQL for user/quota/job metadata.

**Tech Stack:** Go 1.23, Fiber v3, Rod (Chromium CDP), PostgreSQL, Redis, Asynq, MinIO, Docker Compose

**Dev Port:** 3100 (ROG)

---

## File Structure

```
emisell-snapshot/
├── cmd/
│   ├── api/main.go              # API server entrypoint
│   └── worker/main.go           # Worker entrypoint
├── internal/
│   ├── config/config.go         # App configuration
│   ├── handler/
│   │   ├── screenshot.go        # Screenshot endpoint handlers
│   │   ├── auth.go              # API key middleware
│   │   └── health.go            # Health check handler
│   ├── model/
│   │   ├── user.go              # User model
│   │   ├── screenshot.go        # Screenshot job model
│   │   └── device.go            # Device profiles
│   ├── repository/
│   │   ├── user.go              # User DB queries
│   │   └── screenshot.go        # Screenshot job DB queries
│   ├── service/
│   │   ├── screenshot.go        # Screenshot business logic
│   │   ├── queue.go             # Queue producer
│   │   └── storage.go           # MinIO storage service
│   ├── worker/
│   │   ├── processor.go         # Asynq task processor
│   │   └── browser.go           # Rod browser pool
│   └── middleware/
│       ├── ratelimit.go         # Rate limiting
│       └── apikey.go            # API key validation
├── migrations/
│   ├── 001_create_users.sql
│   ├── 002_create_screenshots.sql
│   └── migrate.go
├── docker-compose.yml
├── Dockerfile.api
├── Dockerfile.worker
├── go.mod
├── go.sum
├── .env.example
└── Makefile
```

---

## Task 1: Project Scaffolding & Dependencies

**Files:**
- Create: `go.mod`
- Create: `Makefile`
- Create: `.env.example`
- Create: `docker-compose.yml`
- Create: `internal/config/config.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd ~/emisell-snapshot
go mod init github.com/emisell/emisell-snapshot
```

- [ ] **Step 2: Install core dependencies**

```bash
go get github.com/gofiber/fiber/v3
go get github.com/go-rod/rod
go get github.com/hibiken/asynq
go get github.com/jackc/pgx/v5
go get github.com/minio/minio-go/v7
go get github.com/redis/go-redis/v9
go get github.com/joho/godotenv
go get github.com/google/uuid
```

- [ ] **Step 3: Create .env.example**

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

# MinIO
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

- [ ] **Step 4: Create config loader**

```go
// internal/config/config.go
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	APIPort          string
	APIHost          string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	RedisAddr        string
	RedisPassword    string
	MinioEndpoint    string
	MinioAccessKey   string
	MinioSecretKey   string
	MinioBucket      string
	MinioUseSSL      bool
	WorkerConcurrency int
	BrowserPoolSize  int
	RateLimitPerMin  int
}

func Load() (*Config, error) {
	godotenv.Load()

	workerConc, _ := strconv.Atoi(getEnv("WORKER_CONCURRENCY", "5"))
	browserPool, _ := strconv.Atoi(getEnv("BROWSER_POOL_SIZE", "5"))
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_PER_MINUTE", "30"))
	useSSL, _ := strconv.ParseBool(getEnv("MINIO_USE_SSL", "false"))

	return &Config{
		APIPort:          getEnv("API_PORT", "3100"),
		APIHost:          getEnv("API_HOST", "0.0.0.0"),
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBUser:           getEnv("DB_USER", "snapshot"),
		DBPassword:       getEnv("DB_PASSWORD", "snapshot_secret"),
		DBName:           getEnv("DB_NAME", "emisell_snapshot"),
		RedisAddr:        getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", ""),
		MinioEndpoint:    getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey:   getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinioSecretKey:   getEnv("MINIO_SECRET_KEY", "minioadmin123"),
		MinioBucket:      getEnv("MINIO_BUCKET", "screenshots"),
		MinioUseSSL:      useSSL,
		WorkerConcurrency: workerConc,
		BrowserPoolSize:  browserPool,
		RateLimitPerMin:  rateLimit,
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
```

- [ ] **Step 5: Create docker-compose.yml**

```yaml
version: "3.9"

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: snapshot
      POSTGRES_PASSWORD: snapshot_secret
      POSTGRES_DB: emisell_snapshot
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  minio:
    image: minio/minio:latest
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin123
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - miniodata:/data

volumes:
  pgdata:
  miniodata:
```

- [ ] **Step 6: Create Makefile**

```makefile
.PHONY: dev api worker infra migrate test

infra:
	docker compose up -d postgres redis minio

api:
	go run cmd/api/main.go

worker:
	go run cmd/worker/main.go

dev:
	make infra && sleep 3 && make migrate && make api

migrate:
	go run migrations/migrate.go

test:
	go test ./... -v

build:
	CGO_ENABLED=0 go build -o bin/api cmd/api/main.go
	CGO_ENABLED=0 go build -o bin/worker cmd/worker/main.go

clean:
	docker compose down -v
```

- [ ] **Step 7: Commit**

```bash
git init
git add .
git commit -m "feat: project scaffolding with config and docker-compose"
```

---

## Task 2: Database Schema & Migrations

**Files:**
- Create: `migrations/001_create_users.sql`
- Create: `migrations/002_create_screenshots.sql`
- Create: `migrations/migrate.go`
- Create: `internal/model/user.go`
- Create: `internal/model/screenshot.go`

- [ ] **Step 1: Create users migration**

```sql
-- migrations/001_create_users.sql
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    api_key VARCHAR(64) UNIQUE NOT NULL,
    plan VARCHAR(20) NOT NULL DEFAULT 'free',
    quota_limit INT NOT NULL DEFAULT 1000,
    quota_used INT NOT NULL DEFAULT 0,
    quota_reset_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (NOW() + INTERVAL '30 days'),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_api_key ON users(api_key);
CREATE INDEX idx_users_email ON users(email);
```

- [ ] **Step 2: Create screenshots migration**

```sql
-- migrations/002_create_screenshots.sql
CREATE TABLE IF NOT EXISTS screenshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    url TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    file_path TEXT,
    file_url TEXT,
    file_size BIGINT DEFAULT 0,
    width INT NOT NULL DEFAULT 1280,
    height INT NOT NULL DEFAULT 720,
    format VARCHAR(10) NOT NULL DEFAULT 'png',
    full_page BOOLEAN NOT NULL DEFAULT false,
    device VARCHAR(50),
    wait_for VARCHAR(100),
    delay_ms INT DEFAULT 0,
    error_message TEXT,
    duration_ms INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_screenshots_user_id ON screenshots(user_id);
CREATE INDEX idx_screenshots_status ON screenshots(status);
CREATE INDEX idx_screenshots_created_at ON screenshots(created_at);
```

- [ ] **Step 3: Create migration runner**

```go
// migrations/migrate.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer conn.Close(context.Background())

	migrations := []string{
		"migrations/001_create_users.sql",
		"migrations/002_create_screenshots.sql",
	}

	for _, file := range migrations {
		sql, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("Failed to read %s: %v", file, err)
		}
		_, err = conn.Exec(context.Background(), string(sql))
		if err != nil {
			log.Fatalf("Failed to execute %s: %v", file, err)
		}
		fmt.Printf("✅ Applied: %s\n", file)
	}
	fmt.Println("All migrations applied!")
}
```

- [ ] **Step 4: Create models**

```go
// internal/model/user.go
package model

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	APIKey       string    `json:"api_key"`
	Plan         string    `json:"plan"`
	QuotaLimit   int       `json:"quota_limit"`
	QuotaUsed    int       `json:"quota_used"`
	QuotaResetAt time.Time `json:"quota_reset_at"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
```

```go
// internal/model/screenshot.go
package model

import "time"

type ScreenshotStatus string

const (
	StatusPending    ScreenshotStatus = "pending"
	StatusProcessing ScreenshotStatus = "processing"
	StatusCompleted  ScreenshotStatus = "completed"
	StatusFailed     ScreenshotStatus = "failed"
)

type ScreenshotRequest struct {
	URL       string `json:"url" validate:"required"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Format    string `json:"format,omitempty"`
	FullPage  bool   `json:"full_page,omitempty"`
	Device    string `json:"device,omitempty"`
	WaitFor   string `json:"wait_for,omitempty"`
	DelayMs   int    `json:"delay_ms,omitempty"`
	DPR       int    `json:"dpr,omitempty"`
	Quality   int    `json:"quality,omitempty"`
	Response  string `json:"response,omitempty"` // "json" or "redirect"
}

type Screenshot struct {
	ID           string           `json:"id"`
	UserID       string           `json:"user_id"`
	URL          string           `json:"url"`
	Status       ScreenshotStatus `json:"status"`
	FilePath     string           `json:"file_path,omitempty"`
	FileURL      string           `json:"file_url,omitempty"`
	FileSize     int64            `json:"file_size,omitempty"`
	Width        int              `json:"width"`
	Height       int              `json:"height"`
	Format       string           `json:"format"`
	FullPage     bool             `json:"full_page"`
	Device       string           `json:"device,omitempty"`
	WaitFor      string           `json:"wait_for,omitempty"`
	DelayMs      int              `json:"delay_ms"`
	ErrorMessage string           `json:"error_message,omitempty"`
	DurationMs   int              `json:"duration_ms,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	CompletedAt  *time.Time       `json:"completed_at,omitempty"`
}

type ScreenshotResponse struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	URL        string `json:"url,omitempty"`
	FileURL    string `json:"file_url,omitempty"`
	FileSize   int64  `json:"file_size,omitempty"`
	DurationMs int    `json:"duration_ms,omitempty"`
	Error      string `json:"error,omitempty"`
	CreatedAt  string `json:"created_at"`
}
```

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat: database schema, migrations, and models"
```

---

## Task 3: Device Profiles

**Files:**
- Create: `internal/model/device.go`

- [ ] **Step 1: Create device profiles**

```go
// internal/model/device.go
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
```

- [ ] **Step 2: Commit**

```bash
git add .
git commit -m "feat: device profiles for emulation"
```

---

## Task 4: Repository Layer (Database Queries)

**Files:**
- Create: `internal/repository/db.go`
- Create: `internal/repository/user.go`
- Create: `internal/repository/screenshot.go`

- [ ] **Step 1: Create DB connection helper**

```go
// internal/repository/db.go
package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/emisell/emisell-snapshot/internal/config"
)

func NewPool(cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	return pgxpool.New(context.Background(), dsn)
}
```

- [ ] **Step 2: Create user repository**

```go
// internal/repository/user.go
package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/emisell/emisell-snapshot/internal/model"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) GetByAPIKey(ctx context.Context, apiKey string) (*model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, api_key, plan, quota_limit, quota_used, quota_reset_at, is_active, created_at, updated_at
		 FROM users WHERE api_key = $1 AND is_active = true`, apiKey).
		Scan(&u.ID, &u.Email, &u.APIKey, &u.Plan, &u.QuotaLimit, &u.QuotaUsed, &u.QuotaResetAt, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) Create(ctx context.Context, email string) (*model.User, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return nil, err
	}

	var u model.User
	err = r.pool.QueryRow(ctx,
		`INSERT INTO users (email, api_key) VALUES ($1, $2)
		 RETURNING id, email, api_key, plan, quota_limit, quota_used, quota_reset_at, is_active, created_at, updated_at`,
		email, apiKey).
		Scan(&u.ID, &u.Email, &u.APIKey, &u.Plan, &u.QuotaLimit, &u.QuotaUsed, &u.QuotaResetAt, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) IncrementUsage(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET quota_used = quota_used + 1, updated_at = NOW() WHERE id = $1`, userID)
	return err
}

func (r *UserRepo) CheckQuota(ctx context.Context, userID string) (bool, error) {
	var quotaLimit, quotaUsed int
	err := r.pool.QueryRow(ctx,
		`SELECT quota_limit, quota_used FROM users WHERE id = $1`, userID).
		Scan(&quotaLimit, &quotaUsed)
	if err != nil {
		return false, err
	}
	return quotaUsed < quotaLimit, nil
}

func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return "es_" + hex.EncodeToString(bytes), nil
}
```

- [ ] **Step 3: Create screenshot repository**

```go
// internal/repository/screenshot.go
package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/emisell/emisell-snapshot/internal/model"
)

type ScreenshotRepo struct {
	pool *pgxpool.Pool
}

func NewScreenshotRepo(pool *pgxpool.Pool) *ScreenshotRepo {
	return &ScreenshotRepo{pool: pool}
}

func (r *ScreenshotRepo) Create(ctx context.Context, s *model.Screenshot) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO screenshots (user_id, url, status, width, height, format, full_page, device, wait_for, delay_ms)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id, created_at`,
		s.UserID, s.URL, s.Status, s.Width, s.Height, s.Format, s.FullPage, s.Device, s.WaitFor, s.DelayMs).
		Scan(&s.ID, &s.CreatedAt)
}

func (r *ScreenshotRepo) UpdateStatus(ctx context.Context, id string, status model.ScreenshotStatus, fileURL string, fileSize int64, durationMs int, errMsg string) error {
	now := time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE screenshots SET status = $2, file_url = $3, file_size = $4, duration_ms = $5, error_message = $6, completed_at = $7
		 WHERE id = $1`,
		id, status, fileURL, fileSize, durationMs, errMsg, now)
	return err
}

func (r *ScreenshotRepo) GetByID(ctx context.Context, id string) (*model.Screenshot, error) {
	var s model.Screenshot
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, url, status, file_path, file_url, file_size, width, height, format, full_page, device, wait_for, delay_ms, error_message, duration_ms, created_at, completed_at
		 FROM screenshots WHERE id = $1`, id).
		Scan(&s.ID, &s.UserID, &s.URL, &s.Status, &s.FilePath, &s.FileURL, &s.FileSize, &s.Width, &s.Height, &s.Format, &s.FullPage, &s.Device, &s.WaitFor, &s.DelayMs, &s.ErrorMessage, &s.DurationMs, &s.CreatedAt, &s.CompletedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
```

- [ ] **Step 4: Commit**

```bash
git add .
git commit -m "feat: repository layer for users and screenshots"
```

---

## Task 5: Storage Service (MinIO)

**Files:**
- Create: `internal/service/storage.go`

- [ ] **Step 1: Create MinIO storage service**

```go
// internal/service/storage.go
package service

import (
	"bytes"
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/emisell/emisell-snapshot/internal/config"
)

type StorageService struct {
	client *minio.Client
	bucket string
}

func NewStorageService(cfg *config.Config) (*StorageService, error) {
	client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioUseSSL,
	})
	if err != nil {
		return nil, err
	}

	// Ensure bucket exists
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.MinioBucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		err = client.MakeBucket(ctx, cfg.MinioBucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, err
		}
		// Set bucket policy to public read
		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}]
		}`, cfg.MinioBucket)
		client.SetBucketPolicy(ctx, cfg.MinioBucket, policy)
	}

	return &StorageService{client: client, bucket: cfg.MinioBucket}, nil
}

func (s *StorageService) Upload(ctx context.Context, key string, data []byte, contentType string) (string, int64, error) {
	reader := bytes.NewReader(data)
	info, err := s.client.PutObject(ctx, s.bucket, key, reader, int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", 0, err
	}

	url := fmt.Sprintf("http://%s/%s/%s", s.client.EndpointURL().Host, s.bucket, key)
	return url, info.Size, nil
}
```

- [ ] **Step 2: Commit**

```bash
git add .
git commit -m "feat: MinIO storage service"
```

---

## Task 6: Browser Pool & Screenshot Worker

**Files:**
- Create: `internal/worker/browser.go`
- Create: `internal/worker/processor.go`
- Create: `internal/service/queue.go`

- [ ] **Step 1: Create browser pool**

```go
// internal/worker/browser.go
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
	URL      string
	Width    int
	Height   int
	DPR      float64
	FullPage bool
	Format   string
	Quality  int
	Device   string
	WaitFor  string
	DelayMs  int
	Mobile   bool
	UA       string
}

func (p *BrowserPool) Capture(opts CaptureOptions) ([]byte, int, error) {
	start := time.Now()
	browser := p.Get()

	page := browser.MustPage("")
	defer page.Close()

	// Set viewport
	width := opts.Width
	height := opts.Height
	dpr := opts.DPR
	if dpr == 0 {
		dpr = 1
	}

	// Apply device profile if specified
	if opts.Device != "" {
		if device, ok := model.GetDevice(opts.Device); ok {
			width = device.Width
			height = device.Height
			dpr = device.DPR
			opts.Mobile = device.Mobile
			opts.UA = device.UserAgent
		}
	}

	// Set viewport size
	page.MustSetViewport(width, height, dpr, opts.Mobile)

	// Set user agent if specified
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

	// Wait strategy
	switch opts.WaitFor {
	case "networkidle0", "networkidle":
		page.MustWaitIdle()
	case "domcontentloaded":
		page.MustWaitDOMStable()
	default:
		page.MustWaitLoad()
	}

	// Additional delay
	if opts.DelayMs > 0 {
		time.Sleep(time.Duration(opts.DelayMs) * time.Millisecond)
	}

	// Capture screenshot
	var imgData []byte
	if opts.FullPage {
		imgData, err = page.Screenshot(true, &proto.PageCaptureScreenshot{
			Format:  proto.PageCaptureScreenshotFormat(opts.Format),
			Quality: proto.Int(opts.Quality),
		})
	} else {
		imgData, err = page.Screenshot(false, &proto.PageCaptureScreenshot{
			Format:  proto.PageCaptureScreenshotFormat(opts.Format),
			Quality: proto.Int(opts.Quality),
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("screenshot failed: %w", err)
	}

	duration := int(time.Since(start).Milliseconds())
	return imgData, duration, nil
}
```

- [ ] **Step 2: Create queue service (producer)**

```go
// internal/service/queue.go
package service

import (
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/emisell/emisell-snapshot/internal/config"
)

const TaskScreenshot = "screenshot:capture"

type QueueService struct {
	client *asynq.Client
}

type ScreenshotPayload struct {
	JobID    string `json:"job_id"`
	UserID   string `json:"user_id"`
	URL      string `json:"url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Format   string `json:"format"`
	FullPage bool   `json:"full_page"`
	Device   string `json:"device"`
	WaitFor  string `json:"wait_for"`
	DelayMs  int    `json:"delay_ms"`
	DPR      int    `json:"dpr"`
	Quality  int    `json:"quality"`
}

func NewQueueService(cfg *config.Config) *QueueService {
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})
	return &QueueService{client: client}
}

func (q *QueueService) Enqueue(payload ScreenshotPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	task := asynq.NewTask(TaskScreenshot, data)
	_, err = q.client.Enqueue(task, asynq.MaxRetry(3))
	return err
}

func (q *QueueService) Close() {
	q.client.Close()
}
```

- [ ] **Step 3: Create task processor (consumer)**

```go
// internal/worker/processor.go
package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/emisell/emisell-snapshot/internal/model"
	"github.com/emisell/emisell-snapshot/internal/repository"
	"github.com/emisell/emisell-snapshot/internal/service"
)

type Processor struct {
	pool          *BrowserPool
	storage       *service.StorageService
	screenshotRepo *repository.ScreenshotRepo
	userRepo      *repository.UserRepo
}

func NewProcessor(pool *BrowserPool, storage *service.StorageService, ssRepo *repository.ScreenshotRepo, userRepo *repository.UserRepo) *Processor {
	return &Processor{
		pool:          pool,
		storage:       storage,
		screenshotRepo: ssRepo,
		userRepo:      userRepo,
	}
}

func (p *Processor) HandleScreenshot(ctx context.Context, t *asynq.Task) error {
	var payload service.ScreenshotPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	log.Printf("Processing screenshot job=%s url=%s", payload.JobID, payload.URL)

	// Update status to processing
	p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusProcessing, "", 0, 0, "")

	// Determine format and quality
	format := payload.Format
	if format == "" {
		format = "png"
	}
	quality := payload.Quality
	if quality == 0 {
		quality = 85
	}

	// Capture screenshot
	imgData, durationMs, err := p.pool.Capture(CaptureOptions{
		URL:      payload.URL,
		Width:    payload.Width,
		Height:   payload.Height,
		DPR:      float64(payload.DPR),
		FullPage: payload.FullPage,
		Format:   format,
		Quality:  quality,
		Device:   payload.Device,
		WaitFor:  payload.WaitFor,
		DelayMs:  payload.DelayMs,
	})
	if err != nil {
		p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusFailed, "", 0, 0, err.Error())
		return fmt.Errorf("capture failed: %w", err)
	}

	// Upload to MinIO
	contentType := "image/png"
	if format == "jpeg" {
		contentType = "image/jpeg"
	}
	key := fmt.Sprintf("%s/%s.%s", payload.UserID, payload.JobID, format)
	fileURL, fileSize, err := p.storage.Upload(ctx, key, imgData, contentType)
	if err != nil {
		p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusFailed, "", 0, durationMs, err.Error())
		return fmt.Errorf("upload failed: %w", err)
	}

	// Update status to completed
	p.screenshotRepo.UpdateStatus(ctx, payload.JobID, model.StatusCompleted, fileURL, fileSize, durationMs, "")

	// Increment user usage
	p.userRepo.IncrementUsage(ctx, payload.UserID)

	log.Printf("Completed screenshot job=%s duration=%dms size=%d", payload.JobID, durationMs, fileSize)
	return nil
}
```

- [ ] **Step 4: Commit**

```bash
git add .
git commit -m "feat: browser pool, queue service, and task processor"
```

---

## Task 7: API Handlers & Middleware

**Files:**
- Create: `internal/middleware/apikey.go`
- Create: `internal/middleware/ratelimit.go`
- Create: `internal/handler/screenshot.go`
- Create: `internal/handler/health.go`

- [ ] **Step 1: Create API key middleware**

```go
// internal/middleware/apikey.go
package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/emisell/emisell-snapshot/internal/repository"
)

func APIKeyAuth(userRepo *repository.UserRepo) fiber.Handler {
	return func(c fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}
		if apiKey == "" {
			return c.Status(401).JSON(fiber.Map{
				"error": "API key required. Pass via X-API-Key header or api_key query param.",
			})
		}

		user, err := userRepo.GetByAPIKey(c.Context(), apiKey)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid API key",
			})
		}

		// Check quota
		hasQuota, err := userRepo.CheckQuota(c.Context(), user.ID)
		if err != nil || !hasQuota {
			return c.Status(429).JSON(fiber.Map{
				"error":       "Quota exceeded",
				"quota_limit": user.QuotaLimit,
				"quota_used":  user.QuotaUsed,
			})
		}

		c.Locals("user", user)
		return c.Next()
	}
}
```

- [ ] **Step 2: Create rate limiter**

```go
// internal/middleware/ratelimit.go
package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, maxPerMinute int) fiber.Handler {
	return func(c fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}
		if apiKey == "" {
			return c.Next()
		}

		key := fmt.Sprintf("ratelimit:%s", apiKey)
		ctx := context.Background()

		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			return c.Next() // fail open
		}

		if count == 1 {
			rdb.Expire(ctx, key, time.Minute)
		}

		if count > int64(maxPerMinute) {
			return c.Status(429).JSON(fiber.Map{
				"error":       "Rate limit exceeded",
				"limit":       maxPerMinute,
				"retry_after": "60s",
			})
		}

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", maxPerMinute))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", int64(maxPerMinute)-count))
		return c.Next()
	}
}
```

- [ ] **Step 3: Create screenshot handler**

```go
// internal/handler/screenshot.go
package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/emisell/emisell-snapshot/internal/model"
	"github.com/emisell/emisell-snapshot/internal/repository"
	"github.com/emisell/emisell-snapshot/internal/service"
)

type ScreenshotHandler struct {
	screenshotRepo *repository.ScreenshotRepo
	queue          *service.QueueService
}

func NewScreenshotHandler(ssRepo *repository.ScreenshotRepo, queue *service.QueueService) *ScreenshotHandler {
	return &ScreenshotHandler{
		screenshotRepo: ssRepo,
		queue:          queue,
	}
}

func (h *ScreenshotHandler) Take(c fiber.Ctx) error {
	user := c.Locals("user").(*model.User)

	var req model.ScreenshotRequest
	if err := c.Bind().JSON(&req); err != nil {
		// Try query params for GET requests
		req.URL = c.Query("url", req.URL)
		req.Format = c.Query("format", "png")
		req.Device = c.Query("device")
		req.WaitFor = c.Query("wait_for")
	}

	if req.URL == "" {
		return c.Status(400).JSON(fiber.Map{"error": "url is required"})
	}

	// Defaults
	if req.Width == 0 {
		req.Width = 1280
	}
	if req.Height == 0 {
		req.Height = 720
	}
	if req.Format == "" {
		req.Format = "png"
	}
	if req.Quality == 0 {
		req.Quality = 85
	}
	if req.Response == "" {
		req.Response = "json"
	}

	// Validate format
	if req.Format != "png" && req.Format != "jpeg" {
		return c.Status(400).JSON(fiber.Map{"error": "format must be 'png' or 'jpeg'"})
	}

	// Validate device
	if req.Device != "" {
		if _, ok := model.GetDevice(req.Device); !ok {
			return c.Status(400).JSON(fiber.Map{
				"error":   "unknown device",
				"devices": model.ListDevices(),
			})
		}
	}

	// Create screenshot record
	ss := &model.Screenshot{
		UserID:   user.ID,
		URL:      req.URL,
		Status:   model.StatusPending,
		Width:    req.Width,
		Height:   req.Height,
		Format:   req.Format,
		FullPage: req.FullPage,
		Device:   req.Device,
		WaitFor:  req.WaitFor,
		DelayMs:  req.DelayMs,
	}

	if err := h.screenshotRepo.Create(c.Context(), ss); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create job"})
	}

	// Enqueue task
	err := h.queue.Enqueue(service.ScreenshotPayload{
		JobID:    ss.ID,
		UserID:   user.ID,
		URL:      req.URL,
		Width:    req.Width,
		Height:   req.Height,
		Format:   req.Format,
		FullPage: req.FullPage,
		Device:   req.Device,
		WaitFor:  req.WaitFor,
		DelayMs:  req.DelayMs,
		DPR:      req.DPR,
		Quality:  req.Quality,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to enqueue job"})
	}

	return c.Status(202).JSON(fiber.Map{
		"id":         ss.ID,
		"status":     "pending",
		"url":        req.URL,
		"created_at": ss.CreatedAt,
		"poll_url":   fmt.Sprintf("/v1/screenshots/%s", ss.ID),
	})
}

func (h *ScreenshotHandler) GetStatus(c fiber.Ctx) error {
	id := c.Params("id")
	ss, err := h.screenshotRepo.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "screenshot not found"})
	}

	return c.JSON(model.ScreenshotResponse{
		ID:         ss.ID,
		Status:     string(ss.Status),
		URL:        ss.URL,
		FileURL:    ss.FileURL,
		FileSize:   ss.FileSize,
		DurationMs: ss.DurationMs,
		Error:      ss.ErrorMessage,
		CreatedAt:  ss.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (h *ScreenshotHandler) ListDevices(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"devices": model.Devices,
	})
}
```

- [ ] **Step 4: Create health handler**

```go
// internal/handler/health.go
package handler

import "github.com/gofiber/fiber/v3"

func Health(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "emisell-snapshot",
		"version": "1.0.0",
	})
}
```

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat: API handlers and middleware (auth, rate limit)"
```

---

## Task 8: API Server Entrypoint

**Files:**
- Create: `cmd/api/main.go`

- [ ] **Step 1: Create API server**

```go
// cmd/api/main.go
package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"

	"github.com/emisell/emisell-snapshot/internal/config"
	"github.com/emisell/emisell-snapshot/internal/handler"
	"github.com/emisell/emisell-snapshot/internal/middleware"
	"github.com/emisell/emisell-snapshot/internal/repository"
	"github.com/emisell/emisell-snapshot/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Database
	pool, err := repository.NewPool(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})

	// Repositories
	userRepo := repository.NewUserRepo(pool)
	ssRepo := repository.NewScreenshotRepo(pool)

	// Services
	queue := service.NewQueueService(cfg)
	defer queue.Close()

	// Handlers
	ssHandler := handler.NewScreenshotHandler(ssRepo, queue)

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName: "emisell-snapshot v1.0.0",
	})

	// Public routes
	app.Get("/health", handler.Health)
	app.Get("/v1/devices", ssHandler.ListDevices)

	// Protected routes
	v1 := app.Group("/v1", middleware.RateLimit(rdb, cfg.RateLimitPerMin), middleware.APIKeyAuth(userRepo))
	v1.Post("/screenshots", ssHandler.Take)
	v1.Get("/screenshots", ssHandler.Take) // Also support GET
	v1.Get("/screenshots/:id", ssHandler.GetStatus)

	// Start
	addr := fmt.Sprintf("%s:%s", cfg.APIHost, cfg.APIPort)
	log.Printf("🚀 emisell-snapshot API starting on %s", addr)
	log.Fatal(app.Listen(addr))
}
```

- [ ] **Step 2: Commit**

```bash
git add .
git commit -m "feat: API server entrypoint"
```

---

## Task 9: Worker Entrypoint

**Files:**
- Create: `cmd/worker/main.go`

- [ ] **Step 1: Create worker server**

```go
// cmd/worker/main.go
package main

import (
	"log"

	"github.com/hibiken/asynq"

	"github.com/emisell/emisell-snapshot/internal/config"
	"github.com/emisell/emisell-snapshot/internal/repository"
	"github.com/emisell/emisell-snapshot/internal/service"
	"github.com/emisell/emisell-snapshot/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Database
	pool, err := repository.NewPool(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	// Repositories
	userRepo := repository.NewUserRepo(pool)
	ssRepo := repository.NewScreenshotRepo(pool)

	// Storage
	storage, err := service.NewStorageService(cfg)
	if err != nil {
		log.Fatal("Failed to init storage:", err)
	}

	// Browser pool
	browserPool, err := worker.NewBrowserPool(cfg.BrowserPoolSize)
	if err != nil {
		log.Fatal("Failed to create browser pool:", err)
	}
	defer browserPool.Close()

	// Processor
	processor := worker.NewProcessor(browserPool, storage, ssRepo, userRepo)

	// Asynq server
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
		},
		asynq.Config{
			Concurrency: cfg.WorkerConcurrency,
		},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc(service.TaskScreenshot, processor.HandleScreenshot)

	log.Printf("🔧 emisell-snapshot Worker starting (concurrency=%d, browsers=%d)", cfg.WorkerConcurrency, cfg.BrowserPoolSize)
	if err := srv.Run(mux); err != nil {
		log.Fatal("Worker failed:", err)
	}
}
```

- [ ] **Step 2: Commit**

```bash
git add .
git commit -m "feat: worker entrypoint with browser pool"
```

---

## Task 10: Integration Test & First Run

**Files:**
- Create: `test/integration_test.go`
- Create: `scripts/seed.go`

- [ ] **Step 1: Create seed script (create test user)**

```go
// scripts/seed.go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/emisell/emisell-snapshot/internal/config"
	"github.com/emisell/emisell-snapshot/internal/repository"
)

func main() {
	cfg, _ := config.Load()
	pool, err := repository.NewPool(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepo(pool)
	user, err := userRepo.Create(context.Background(), "admin@emisell.com")
	if err != nil {
		log.Fatal("Failed to create user:", err)
	}

	fmt.Printf("✅ Test user created!\n")
	fmt.Printf("   Email:   %s\n", user.Email)
	fmt.Printf("   API Key: %s\n", user.APIKey)
	fmt.Printf("   Quota:   %d screenshots\n", user.QuotaLimit)
}
```

- [ ] **Step 2: Run full stack test**

```bash
# Start infrastructure
make infra
sleep 5

# Run migrations
make migrate

# Seed test user
go run scripts/seed.go

# Start worker (background)
make worker &

# Start API
make api &

# Test screenshot
curl -X POST http://localhost:3100/v1/screenshots \
  -H "X-API-Key: <your_api_key>" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com", "width": 1280, "height": 720, "format": "png"}'
```

- [ ] **Step 3: Verify screenshot was captured**

```bash
# Poll status
curl http://localhost:3100/v1/screenshots/<job_id> \
  -H "X-API-Key: <your_api_key>"

# Expected: status=completed, file_url present
```

- [ ] **Step 4: Commit**

```bash
git add .
git commit -m "feat: seed script and integration test"
```

---

## Summary

| Task | Description | Est. Time |
|------|-------------|-----------|
| 1 | Project scaffolding & deps | 10 min |
| 2 | Database schema & migrations | 10 min |
| 3 | Device profiles | 5 min |
| 4 | Repository layer | 15 min |
| 5 | Storage service (MinIO) | 10 min |
| 6 | Browser pool & worker | 20 min |
| 7 | API handlers & middleware | 15 min |
| 8 | API server entrypoint | 5 min |
| 9 | Worker entrypoint | 5 min |
| 10 | Integration test & first run | 10 min |
| **Total** | | **~105 min** |
