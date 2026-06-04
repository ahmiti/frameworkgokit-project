package ipfilter

import (
    "github.com/gofiber/fiber/v2"
)

type Config struct {
    AllowedIPs []string
}

func New(cfg Config) fiber.Handler {
    allowed := make(map[string]bool)
    for _, ip := range cfg.AllowedIPs {
        allowed[ip] = true
    }
    return func(c *fiber.Ctx) error {
        clientIP := c.IP()
        if !allowed[clientIP] {
            return c.Status(403).JSON(fiber.Map{
                "error": fiber.Map{
                    "code":    "forbidden",
                    "message": "IP not allowed",
                },
            })
        }
        return c.Next()
    }
}
