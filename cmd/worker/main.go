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
