package bodylimit

import (
    "github.com/gofiber/fiber/v2"
)

func New(limit int) fiber.Handler {
    return func(c *fiber.Ctx) error {
        c.Request().Header.Set("Content-Length", "")
        return c.Next()
    }
}
