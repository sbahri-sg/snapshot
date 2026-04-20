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
	v1.Get("/screenshots", ssHandler.Take)
	v1.Get("/screenshots/:id", ssHandler.GetStatus)

	// Start
	addr := fmt.Sprintf("%s:%s", cfg.APIHost, cfg.APIPort)
	log.Printf("🚀 emisell-snapshot API starting on %s", addr)
	log.Fatal(app.Listen(addr))
}
