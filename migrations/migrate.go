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
