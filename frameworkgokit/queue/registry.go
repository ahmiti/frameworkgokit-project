package queue

import (
    "context"
    "fmt"
    "sync"
)

// Constructor is a function that creates a new queue driver instance
type Constructor func(ctx context.Context, dsn string) (Queue, error)

var (
    driversMu sync.RWMutex
    drivers   = make(map[string]Constructor)
)

// Register registers a queue driver by name
func Register(name string, ctor Constructor) {
    driversMu.Lock()
    defer driversMu.Unlock()
    if ctor == nil {
        panic("queue: Register constructor is nil")
    }
    if _, dup := drivers[name]; dup {
        panic("queue: Register called twice for driver " + name)
    }
    drivers[name] = ctor
}

// Open opens a queue connection using the registered driver
func Open(ctx context.Context, driverName, dsn string) (Queue, error) {
    driversMu.RLock()
    ctor, ok := drivers[driverName]
    driversMu.RUnlock()
    if !ok {
        return nil, fmt.Errorf("queue: unknown driver %q (forgotten import?)", driverName)
    }
    return ctor(ctx, dsn)
}
