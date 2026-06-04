package safewrite

import (
    "fmt"
    "os"
    "path/filepath"
)

func WriteFile(path string, data []byte, perm os.FileMode) error {
    // Vérifier si le fichier existe déjà
    if _, err := os.Stat(path); err == nil {
        return fmt.Errorf("file already exists: %s (refusing to overwrite)", path)
    }
    
    // Créer le dossier parent si nécessaire
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    
    // Écrire dans un fichier temporaire
    tmpPath := path + ".tmp"
    if err := os.WriteFile(tmpPath, data, perm); err != nil {
        return err
    }
    
    // Renommer atomiquement
    return os.Rename(tmpPath, path)
}

func WriteFileForce(path string, data []byte, perm os.FileMode) error {
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    return os.WriteFile(path, data, perm)
}
