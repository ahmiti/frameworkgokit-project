package cmd

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"

    "github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
    Use:   "new <type> <name>",
    Short: "Scaffold a new project",
    Args:  cobra.ExactArgs(2),
    RunE: func(cmd *cobra.Command, args []string) error {
        serviceType := args[0]
        name := args[1]

        org, _ := cmd.Flags().GetString("org")
        if org == "" {
            org = "github.com/corg"
        }

        if err := os.MkdirAll(name, 0755); err != nil {
            return err
        }

        fmt.Printf("Creating %s service: %s\n", serviceType, name)

        if err := createMainFile(name, org, serviceType); err != nil {
            return err
        }

        if err := createConfigFile(name); err != nil {
            return err
        }

        if err := createMakefile(name); err != nil {
            return err
        }

        if err := runGoModInit(name, org+"/"+name); err != nil {
            return err
        }

        fmt.Printf("\n✅ Service %s created successfully!\n", name)
        fmt.Printf("\nNext steps:\n")
        fmt.Printf("  cd %s\n", name)
        fmt.Printf("  make dev\n")
        return nil
    },
}

func createMainFile(dir, modulePath, serviceType string) error {
    content := `package main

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
        Name string ` + "`yaml:\"name\" validate:\"required\"`" + `
        Env  string ` + "`yaml:\"env\" validate:\"oneof=dev staging prod\"`" + `
    } ` + "`yaml:\"service\"`" + `
    HTTP server.Config ` + "`yaml:\"http\"`" + `
    Log  logger.Config ` + "`yaml:\"logger\"`" + `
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
`
    path := filepath.Join(dir, "cmd", "server", "main.go")
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    return os.WriteFile(path, []byte(content), 0644)
}

func createConfigFile(dir string) error {
    content := `service:
  name: my-service
  env: development

http:
  addr: "8080"
  read_timeout: 15s
  write_timeout: 30s
  drain_timeout: 30s

logger:
  level: debug
  format: json
`
    path := filepath.Join(dir, "config", "config.yaml")
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    return os.WriteFile(path, []byte(content), 0644)
}

func createMakefile(dir string) error {
    content := `.PHONY: dev test build docker

dev:
	go run cmd/server/main.go

test:
	go test -race ./...

build:
	go build -o bin/server cmd/server/main.go

docker:
	docker build -t $(shell basename $(CURDIR)):latest .
`
    return os.WriteFile(filepath.Join(dir, "Makefile"), []byte(content), 0644)
}

func runGoModInit(dir, modulePath string) error {
    cmd := exec.Command("go", "mod", "init", modulePath)
    cmd.Dir = dir
    if err := cmd.Run(); err != nil {
        return err
    }

    cmd = exec.Command("go", "get", "github.com/corg/frameworkgokit@latest")
    cmd.Dir = dir
    return cmd.Run()
}

func init() {
    newCmd.Flags().String("org", "github.com/corg", "Organization/group path")
    newCmd.Flags().String("db", "", "Database driver")
    newCmd.Flags().String("cache", "", "Cache driver")
}
