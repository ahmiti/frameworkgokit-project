package local

import (
    "context"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    "github.com/corg/frameworkgokit/storage"
)

type LocalStorage struct {
    basePath string
}

func init() {
    storage.Register("local", New)
}

// New creates a new local filesystem storage
func New(ctx context.Context, dsn string) (storage.Storage, error) {
    basePath := dsn
    if basePath == "" {
        basePath = "/tmp/frameworkgokit-storage"
    }
    if err := os.MkdirAll(basePath, 0755); err != nil {
        return nil, err
    }
    return &LocalStorage{basePath: basePath}, nil
}

func (l *LocalStorage) Put(ctx context.Context, key string, reader io.Reader, contentType string) error {
    path := filepath.Join(l.basePath, key)
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    file, err := os.Create(path)
    if err != nil {
        return err
    }
    defer file.Close()
    _, err = io.Copy(file, reader)
    return err
}

func (l *LocalStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
    path := filepath.Join(l.basePath, key)
    return os.Open(path)
}

func (l *LocalStorage) Stat(ctx context.Context, key string) (*storage.ObjectInfo, error) {
    path := filepath.Join(l.basePath, key)
    info, err := os.Stat(path)
    if err != nil {
        if os.IsNotExist(err) {
            return nil, fmt.Errorf("object not found: %s", key)
        }
        return nil, err
    }
    return &storage.ObjectInfo{
        Key:          key,
        Size:         info.Size(),
        LastModified: info.ModTime(),
    }, nil
}

func (l *LocalStorage) Delete(ctx context.Context, key string) error {
    path := filepath.Join(l.basePath, key)
    return os.RemoveAll(path)
}

func (l *LocalStorage) SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
    path := filepath.Join(l.basePath, key)
    return "file://" + path, nil
}

func (l *LocalStorage) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error) {
    path := filepath.Join(l.basePath, prefix)
    var objects []storage.ObjectInfo
    err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if !info.IsDir() {
            rel, _ := filepath.Rel(l.basePath, p)
            objects = append(objects, storage.ObjectInfo{
                Key:          rel,
                Size:         info.Size(),
                LastModified: info.ModTime(),
            })
        }
        return nil
    })
    return objects, err
}

func (l *LocalStorage) Close() error {
    return nil
}
