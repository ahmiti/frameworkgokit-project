package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/spf13/cobra"
)

var addHandlerCmd = &cobra.Command{
    Use:   "handler <name>",
    Short: "Add a new HTTP handler",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        name := args[0]
        resource, _ := cmd.Flags().GetString("resource")
        if resource == "" {
            resource = strings.ToLower(name) + "s"
        }

        projectRoot, err := findProjectRoot()
        if err != nil {
            return err
        }

        content := fmt.Sprintf(`package http

import (
    "github.com/gofiber/fiber/v2"
)

type %sHandler struct {}

func New%sHandler() *%sHandler {
    return &%sHandler{}
}

func (h *%sHandler) Register(app *fiber.App) {
    app.Get("/v1/%s", h.List)
    app.Get("/v1/%s/:id", h.Get)
    app.Post("/v1/%s", h.Create)
    app.Put("/v1/%s/:id", h.Update)
    app.Delete("/v1/%s/:id", h.Delete)
}

func (h *%sHandler) List(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"data": []string{}})
}

func (h *%sHandler) Get(c *fiber.Ctx) error {
    id := c.Params("id")
    return c.JSON(fiber.Map{"id": id})
}

func (h *%sHandler) Create(c *fiber.Ctx) error {
    return c.Status(201).JSON(fiber.Map{"message": "created"})
}

func (h *%sHandler) Update(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"updated": true})
}

func (h *%sHandler) Delete(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"deleted": true})
}
`,
            strings.Title(name), strings.Title(name), strings.Title(name), strings.Title(name),
            strings.Title(name), resource, resource, resource, resource, resource,
            strings.Title(name), strings.Title(name), strings.Title(name), strings.Title(name), strings.Title(name))

        targetFile := filepath.Join(projectRoot, "internal", "delivery", "http",
            strings.ToLower(name)+"_handler.go")

        if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
            return err
        }
        if err := os.WriteFile(targetFile, []byte(content), 0644); err != nil {
            return err
        }

        fmt.Printf("✅ Created handler: %s\n", targetFile)
        fmt.Println("\n📝 Next step: Register the handler in cmd/server/main.go")
        return nil
    },
}

func init() {
    addHandlerCmd.Flags().String("resource", "", "Resource path (plural)")
    addCmd.AddCommand(addHandlerCmd)
}
