package db

import (
    "context"
    "fmt"
    "sync"
)

// Constructor is a function that creates a new database driver instance
type Constructor func(ctx context.Context, dsn string) (DB, error)

var (
    driversMu sync.RWMutex
    drivers   = make(map[string]Constructor)
)

// Register registers a database driver by name
func Register(name string, ctor Constructor) {
    driversMu.Lock()
    defer driversMu.Unlock()
    if ctor == nil {
        panic("db: Register constructor is nil")
    }
    if _, dup := drivers[name]; dup {
        panic("db: Register called twice for driver " + name)
    }
    drivers[name] = ctor
}

// Open opens a database connection using the registered driver
func Open(ctx context.Context, driverName, dsn string) (DB, error) {
    driversMu.RLock()
    ctor, ok := drivers[driverName]
    driversMu.RUnlock()
    if !ok {
        return nil, fmt.Errorf("db: unknown driver %q (forgotten import?)", driverName)
    }
    return ctor(ctx, dsn)
}
