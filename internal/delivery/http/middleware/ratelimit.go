package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/infrastructure/redis"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

func RateLimit(tokens *redis.TokenStore, limit int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.IP()
		allowed, err := tokens.SlidingWindowRateLimit(c.Context(), key, limit, window)
		if err != nil || !allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(apierr.New(429, "too many requests", ""))
		}
		return c.Next()
	}
}
