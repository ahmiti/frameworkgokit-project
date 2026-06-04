package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/spf13/cobra"
)

var addMigrationCmd = &cobra.Command{
    Use:   "migration <name>",
    Short: "Add a new database migration",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        name := args[0]

        projectRoot, err := findProjectRoot()
        if err != nil {
            return err
        }

        timestamp := time.Now().UnixNano()
        upFile := filepath.Join(projectRoot, "migrations",
            fmt.Sprintf("%d_%s.up.sql", timestamp, name))
        downFile := filepath.Join(projectRoot, "migrations",
            fmt.Sprintf("%d_%s.down.sql", timestamp, name))

        upContent := fmt.Sprintf("-- Migration: %s\n-- Created: %s\n\nCREATE TABLE IF NOT EXISTS %s ();\n",
            name, time.Now().Format(time.RFC3339), name)
        downContent := fmt.Sprintf("-- Rollback: %s\n-- Created: %s\n\nDROP TABLE IF EXISTS %s;\n",
            name, time.Now().Format(time.RFC3339), name)

        if err := os.MkdirAll(filepath.Dir(upFile), 0755); err != nil {
            return err
        }
        if err := os.WriteFile(upFile, []byte(upContent), 0644); err != nil {
            return err
        }
        if err := os.WriteFile(downFile, []byte(downContent), 0644); err != nil {
            return err
        }

        fmt.Printf("✅ Created migration: %s\n", upFile)
        fmt.Printf("✅ Created rollback: %s\n", downFile)
        return nil
    },
}

func init() {
    addCmd.AddCommand(addMigrationCmd)
}
