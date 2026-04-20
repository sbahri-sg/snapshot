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
			return c.Next()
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
