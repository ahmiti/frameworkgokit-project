package main

import (
    "context"
    "log"
    "os"

    "github.com/corg/frameworkgokit/config"
    "github.com/corg/frameworkgokit/logger"
    "github.com/corg/frameworkgokit/server"
    "github.com/gofiber/fiber/v2"
)

type AppConfig struct {
    Service struct {
        Name string `yaml:"name" validate:"required"`
        Env  string `yaml:"env" validate:"oneof=dev staging prod"`
    } `yaml:"service"`
    HTTP server.Config `yaml:"http"`
    Log  logger.Config `yaml:"logger"`
}

func main() {
    loader := config.NewLoader("config")
    var cfg AppConfig
    if err := loader.Load(&cfg); err != nil {
        log.Fatalf("failed to load config: %v", err)
    }

    log := logger.New(cfg.Log, cfg.Service.Name, cfg.Service.Env)

    srv := server.New(cfg.HTTP)

    srv.RegisterRoutes(func(app *fiber.App) {
        app.Get("/", func(c *fiber.Ctx) error {
            return c.JSON(fiber.Map{"message": "Hello, FrameworkGokit!"})
        })
    })

    if err := srv.Start(context.Background()); err != nil {
        log.Error("server error", "error", err)
        os.Exit(1)
    }
}
