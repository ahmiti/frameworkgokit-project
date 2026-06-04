package timeout

import (
    "time"

    "github.com/gofiber/fiber/v2"
)

func New(timeout time.Duration) fiber.Handler {
    return func(c *fiber.Ctx) error {
        errChan := make(chan error, 1)
        go func() {
            errChan <- c.Next()
        }()
        select {
        case err := <-errChan:
            return err
        case <-time.After(timeout):
            return c.Status(503).JSON(fiber.Map{
                "error": fiber.Map{
                    "code":    "timeout",
                    "message": "request timeout",
                },
            })
        }
    }
}
