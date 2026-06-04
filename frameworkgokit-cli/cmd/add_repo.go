package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/spf13/cobra"
)

var addRepoCmd = &cobra.Command{
    Use:   "repo <name>",
    Short: "Add a new repository",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        name := args[0]
        driver, _ := cmd.Flags().GetString("driver")
        if driver == "" {
            driver = "postgres"
        }

        projectRoot, err := findProjectRoot()
        if err != nil {
            return err
        }

        content := fmt.Sprintf(`package repository

import (
    "context"
    "github.com/corg/frameworkgokit/db"
    "github.com/corg/frameworkgokit-project/internal/domain"
)

type %sRepository struct {
    db db.DB
}

func New%sRepository(db db.DB) *%sRepository {
    return &%sRepository{db: db}
}

func (r *%sRepository) Get(ctx context.Context, id string) (*domain.%s, error) {
    // TODO: Implement Get
    return nil, nil
}

func (r *%sRepository) Create(ctx context.Context, entity *domain.%s) error {
    // TODO: Implement Create
    return nil
}

func (r *%sRepository) Update(ctx context.Context, entity *domain.%s) error {
    // TODO: Implement Update
    return nil
}

func (r *%sRepository) Delete(ctx context.Context, id string) error {
    // TODO: Implement Delete
    return nil
}
`,
            strings.Title(name), strings.Title(name), strings.Title(name),
            strings.Title(name), strings.Title(name), strings.Title(name),
            strings.Title(name), strings.Title(name), strings.Title(name), strings.Title(name))

        targetFile := filepath.Join(projectRoot, "internal", "repository",
            strings.ToLower(name)+"_repo_"+driver+".go")

        if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
            return err
        }
        if err := os.WriteFile(targetFile, []byte(content), 0644); err != nil {
            return err
        }

        fmt.Printf("✅ Created repository: %s\n", targetFile)
        return nil
    },
}

func init() {
    addRepoCmd.Flags().String("driver", "postgres", "Database driver")
    addCmd.AddCommand(addRepoCmd)
}
