package ratelimit

import (
    "context"
    "fmt"
    "time"

    "github.com/corg/frameworkgokit/cache"
    "github.com/gofiber/fiber/v2"
)

// RateLimiter implements a sliding window rate limiter
type RateLimiter struct {
    cache  cache.Cache
    limit  int64
    window time.Duration
}

// New creates a new rate limiter
func New(cache cache.Cache, limit int64, window time.Duration) *RateLimiter {
    return &RateLimiter{
        cache:  cache,
        limit:  limit,
        window: window,
    }
}

// Middleware returns a fiber handler that enforces rate limiting
func (r *RateLimiter) Middleware(keyFunc func(*fiber.Ctx) string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        key := keyFunc(c)
        if key == "" {
            key = c.IP()
        }

        ctx := context.Background()
        countKey := fmt.Sprintf("ratelimit:%s:count", key)
        resetKey := fmt.Sprintf("ratelimit:%s:reset", key)

        // Get current count
        countBytes, err := r.cache.Get(ctx, countKey)
        var current int64
        if err == nil && countBytes != nil {
            current = int64(countBytes[0])
        }

        if current >= r.limit {
            c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", r.limit))
            c.Set("X-RateLimit-Remaining", "0")
            return c.Status(429).JSON(fiber.Map{
                "error": fiber.Map{
                    "code":    "rate_limited",
                    "message": "too many requests",
                },
            })
        }

        // Increment count
        current++
        r.cache.Set(ctx, countKey, []byte{byte(current)}, r.window)
        if current == 1 {
            r.cache.Set(ctx, resetKey, []byte{byte(time.Now().Add(r.window).Unix())}, r.window)
        }

        c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", r.limit))
        c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", r.limit-current))

        return c.Next()
    }
}

// IPKey returns the client's IP address as the rate limit key
func IPKey(c *fiber.Ctx) string {
    return c.IP()
}

// UserIDKey returns the authenticated user ID as the rate limit key
func UserIDKey(c *fiber.Ctx) string {
    if p := c.Locals("principal"); p != nil {
        // Type assertion to get user ID
        return fmt.Sprintf("%v", p)
    }
    return ""
}
