package cache

import (
    "context"
    "fmt"
    "sync"
)

// Constructor is a function that creates a new cache driver instance
type Constructor func(ctx context.Context, dsn string) (Cache, error)

var (
    driversMu sync.RWMutex
    drivers   = make(map[string]Constructor)
)

// Register registers a cache driver by name
func Register(name string, ctor Constructor) {
    driversMu.Lock()
    defer driversMu.Unlock()
    if ctor == nil {
        panic("cache: Register constructor is nil")
    }
    if _, dup := drivers[name]; dup {
        panic("cache: Register called twice for driver " + name)
    }
    drivers[name] = ctor
}

// Open opens a cache connection using the registered driver
func Open(ctx context.Context, driverName, dsn string) (Cache, error) {
    driversMu.RLock()
    ctor, ok := drivers[driverName]
    driversMu.RUnlock()
    if !ok {
        return nil, fmt.Errorf("cache: unknown driver %q (forgotten import?)", driverName)
    }
    return ctor(ctx, dsn)
}
