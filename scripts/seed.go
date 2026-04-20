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
