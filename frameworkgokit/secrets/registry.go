package secrets

import (
    "context"
    "fmt"
    "sync"
)

// Constructor is a function that creates a new secrets driver instance
type Constructor func(ctx context.Context, dsn string) (Secrets, error)

var (
    driversMu sync.RWMutex
    drivers   = make(map[string]Constructor)
)

// Register registers a secrets driver by name
func Register(name string, ctor Constructor) {
    driversMu.Lock()
    defer driversMu.Unlock()
    if ctor == nil {
        panic("secrets: Register constructor is nil")
    }
    if _, dup := drivers[name]; dup {
        panic("secrets: Register called twice for driver " + name)
    }
    drivers[name] = ctor
}

// Open opens a secrets connection using the registered driver
func Open(ctx context.Context, driverName, dsn string) (Secrets, error) {
    driversMu.RLock()
    ctor, ok := drivers[driverName]
    driversMu.RUnlock()
    if !ok {
        return nil, fmt.Errorf("secrets: unknown driver %q (forgotten import?)", driverName)
    }
    return ctor(ctx, dsn)
}
