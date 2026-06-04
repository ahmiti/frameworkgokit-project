package cmd

import (
    "fmt"
    "os"
    "path/filepath"
)

func findProjectRoot() (string, error) {
    dir, err := os.Getwd()
    if err != nil {
        return "", err
    }

    for {
        if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
            return dir, nil
        }
        parent := filepath.Dir(dir)
        if parent == dir {
            break
        }
        dir = parent
    }

    return "", fmt.Errorf("no go.mod found in current or parent directories")
}
