package safewrite

import (
    "fmt"
    "os"
    "path/filepath"
)

func WriteFile(path string, data []byte, perm os.FileMode) error {
    if _, err := os.Stat(path); err == nil {
        return fmt.Errorf("file already exists: %s (refusing to overwrite)", path)
    }
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    tmpPath := path + ".tmp"
    if err := os.WriteFile(tmpPath, data, perm); err != nil {
        return err
    }
    return os.Rename(tmpPath, path)
}

func WriteFileForce(path string, data []byte, perm os.FileMode) error {
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    return os.WriteFile(path, data, perm)
}
