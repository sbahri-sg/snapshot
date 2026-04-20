package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/emisell/emisell-snapshot/internal/model"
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

func GetUser(c fiber.Ctx) *model.User {
	u, _ := c.Locals("user").(*model.User)
	return u
}
