package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	APIPort           string
	APIHost           string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	RedisAddr         string
	RedisPassword     string
	MinioEndpoint     string
	MinioAccessKey    string
	MinioSecretKey    string
	MinioBucket       string
	MinioUseSSL       bool
	WorkerConcurrency int
	BrowserPoolSize   int
	RateLimitPerMin   int
}

func Load() (*Config, error) {
	godotenv.Load()

	workerConc, _ := strconv.Atoi(getEnv("WORKER_CONCURRENCY", "5"))
	browserPool, _ := strconv.Atoi(getEnv("BROWSER_POOL_SIZE", "5"))
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_PER_MINUTE", "30"))
	useSSL, _ := strconv.ParseBool(getEnv("MINIO_USE_SSL", "false"))

	return &Config{
		APIPort:           getEnv("API_PORT", "3100"),
		APIHost:           getEnv("API_HOST", "0.0.0.0"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "snapshot"),
		DBPassword:        getEnv("DB_PASSWORD", "snapshot_secret"),
		DBName:            getEnv("DB_NAME", "emisell_snapshot"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		MinioEndpoint:     getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey:    getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinioSecretKey:    getEnv("MINIO_SECRET_KEY", "minioadmin123"),
		MinioBucket:       getEnv("MINIO_BUCKET", "screenshots"),
		MinioUseSSL:       useSSL,
		WorkerConcurrency: workerConc,
		BrowserPoolSize:   browserPool,
		RateLimitPerMin:   rateLimit,
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
