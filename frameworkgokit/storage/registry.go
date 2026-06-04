package storage

import (
    "context"
    "fmt"
    "sync"
)

// Constructor is a function that creates a new storage driver instance
type Constructor func(ctx context.Context, dsn string) (Storage, error)

var (
    driversMu sync.RWMutex
    drivers   = make(map[string]Constructor)
)

// Register registers a storage driver by name
func Register(name string, ctor Constructor) {
    driversMu.Lock()
    defer driversMu.Unlock()
    if ctor == nil {
        panic("storage: Register constructor is nil")
    }
    if _, dup := drivers[name]; dup {
        panic("storage: Register called twice for driver " + name)
    }
    drivers[name] = ctor
}

// Open opens a storage connection using the registered driver
func Open(ctx context.Context, driverName, dsn string) (Storage, error) {
    driversMu.RLock()
    ctor, ok := drivers[driverName]
    driversMu.RUnlock()
    if !ok {
        return nil, fmt.Errorf("storage: unknown driver %q (forgotten import?)", driverName)
    }
    return ctor(ctx, dsn)
}
