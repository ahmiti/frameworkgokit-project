package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/spf13/cobra"
)

var addUsecaseCmd = &cobra.Command{
    Use:   "usecase <name>",
    Short: "Add a new use case",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        name := args[0]

        projectRoot, err := findProjectRoot()
        if err != nil {
            return err
        }

        content := fmt.Sprintf(`package usecase

import "context"

type %sInput struct {}
type %sOutput struct {}

type %sUsecase struct {}

func New%sUsecase() *%sUsecase {
    return &%sUsecase{}
}

func (u *%sUsecase) Execute(ctx context.Context, input %sInput) (*%sOutput, error) {
    // TODO: Implement business logic
    return &%sOutput{}, nil
}
`,
            strings.Title(name), strings.Title(name), strings.Title(name),
            strings.Title(name), strings.Title(name), strings.Title(name),
            strings.Title(name), strings.Title(name), strings.Title(name))

        targetFile := filepath.Join(projectRoot, "internal", "usecase",
            strings.ToLower(name)+".go")

        if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
            return err
        }
        if err := os.WriteFile(targetFile, []byte(content), 0644); err != nil {
            return err
        }

        fmt.Printf("✅ Created use case: %s\n", targetFile)
        return nil
    },
}

func init() {
    addCmd.AddCommand(addUsecaseCmd)
}
