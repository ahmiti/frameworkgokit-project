package server

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/corg/frameworkgokit/errors"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/recover"
    "github.com/gofiber/fiber/v2/middleware/requestid"
)

type Config struct {
    Addr         string        `yaml:"addr" validate:"required"`
    ReadTimeout  time.Duration `yaml:"read_timeout"`
    WriteTimeout time.Duration `yaml:"write_timeout"`
    DrainTimeout time.Duration `yaml:"drain_timeout"`
}

type Server struct {
    app       *fiber.App
    cfg       Config
    readiness bool
}

func New(cfg Config) *Server {
    if cfg.ReadTimeout == 0 {
        cfg.ReadTimeout = 15 * time.Second
    }
    if cfg.WriteTimeout == 0 {
        cfg.WriteTimeout = 30 * time.Second
    }
    if cfg.DrainTimeout == 0 {
        cfg.DrainTimeout = 30 * time.Second
    }

    app := fiber.New(fiber.Config{
        ReadTimeout:  cfg.ReadTimeout,
        WriteTimeout: cfg.WriteTimeout,
        ErrorHandler: errorHandler,
    })

    app.Use(recover.New())
    app.Use(requestid.New())
    app.Use(loggerMiddleware)
    app.Use(corsMiddleware)

    app.Get("/health/live", livenessHandler)
    app.Get("/health/ready", readinessHandler)
    app.Get("/metrics", metricsHandler)

    return &Server{app: app, cfg: cfg, readiness: true}
}

func (s *Server) SetReadiness(ready bool) {
    s.readiness = ready
}

func (s *Server) App() *fiber.App {
    return s.app
}

func (s *Server) RegisterRoutes(fn func(*fiber.App)) {
    fn(s.app)
}

func (s *Server) Start(ctx context.Context) error {
    go func() {
        if err := s.app.Listen(":" + s.cfg.Addr); err != nil {
            fmt.Printf("server error: %v\n", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    s.SetReadiness(false)

    shutdownCtx, cancel := context.WithTimeout(ctx, s.cfg.DrainTimeout)
    defer cancel()

    if err := s.app.ShutdownWithContext(shutdownCtx); err != nil {
        return fmt.Errorf("server shutdown failed: %w", err)
    }

    return nil
}

func livenessHandler(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"status": "alive"})
}

func readinessHandler(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"status": "ready"})
}

func metricsHandler(c *fiber.Ctx) error {
    return c.SendString("# Prometheus metrics endpoint\n")
}

func loggerMiddleware(c *fiber.Ctx) error {
    return c.Next()
}

func corsMiddleware(c *fiber.Ctx) error {
    c.Set("Access-Control-Allow-Origin", "*")
    c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
    c.Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
    if c.Method() == "OPTIONS" {
        return c.SendStatus(204)
    }
    return c.Next()
}

func errorHandler(c *fiber.Ctx, err error) error {
    if e, ok := err.(*errors.Error); ok {
        return c.Status(errors.HTTPStatus(e.Kind())).JSON(fiber.Map{
            "error": fiber.Map{
                "code":       e.Code(),
                "message":    e.Message(),
                "request_id": c.GetRespHeader("X-Request-ID"),
            },
        })
    }

    return c.Status(500).JSON(fiber.Map{
        "error": fiber.Map{
            "code":       "internal",
            "message":    "internal server error",
            "request_id": c.GetRespHeader("X-Request-ID"),
        },
    })
}
