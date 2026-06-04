package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/spf13/cobra"
)

var addDomainCmd = &cobra.Command{
    Use:   "domain <name>",
    Short: "Add a new domain entity",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        name := args[0]

        projectRoot, err := findProjectRoot()
        if err != nil {
            return err
        }

        content := fmt.Sprintf(`package domain

import (
    "time"
    "github.com/corg/frameworkgokit/id"
)

type %s struct {
    ID        string    `+"`json:\"id\"`"+`
    CreatedAt time.Time `+"`json:\"created_at\"`"+`
    UpdatedAt time.Time `+"`json:\"updated_at\"`"+`
}

func New%s() *%s {
    now := time.Now().UTC()
    return &%s{
        ID:        id.NewResourceID("%s"),
        CreatedAt: now,
        UpdatedAt: now,
    }
}

func (e *%s) Validate() error {
    // TODO: Add validation logic
    return nil
}
`,
            strings.Title(name), strings.Title(name), strings.Title(name),
            strings.Title(name), strings.ToLower(name)[:3], strings.Title(name))

        targetFile := filepath.Join(projectRoot, "internal", "domain",
            strings.ToLower(name)+".go")

        if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
            return err
        }
        if err := os.WriteFile(targetFile, []byte(content), 0644); err != nil {
            return err
        }

        fmt.Printf("✅ Created domain entity: %s\n", targetFile)
        return nil
    },
}

func init() {
    addCmd.AddCommand(addDomainCmd)
}
