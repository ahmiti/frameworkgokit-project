package memory

import (
    "context"
    "sync"
    "time"

    "github.com/corg/frameworkgokit/cache"
)

type item struct {
    value   []byte
    expires time.Time
}

type MemoryCache struct {
    mu    sync.RWMutex
    store map[string]item
}

func init() {
    cache.Register("memory", New)
}

// New creates a new in-memory cache (for testing)
func New(ctx context.Context, dsn string) (cache.Cache, error) {
    return &MemoryCache{
        store: make(map[string]item),
    }, nil
}

func (m *MemoryCache) Get(ctx context.Context, key string) ([]byte, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()

    it, ok := m.store[key]
    if !ok {
        return nil, cache.ErrMiss{}
    }
    if !it.expires.IsZero() && it.expires.Before(time.Now()) {
        delete(m.store, key)
        return nil, cache.ErrMiss{}
    }
    return it.value, nil
}

func (m *MemoryCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    expires := time.Time{}
    if ttl > 0 {
        expires = time.Now().Add(ttl)
    }
    m.store[key] = item{value: value, expires: expires}
    return nil
}

func (m *MemoryCache) Del(ctx context.Context, keys ...string) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    for _, key := range keys {
        delete(m.store, key)
    }
    return nil
}

func (m *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    _, ok := m.store[key]
    return ok, nil
}

func (m *MemoryCache) Incr(ctx context.Context, key string) (int64, error) {
    m.mu.Lock()
    defer m.mu.Unlock()

    var val int64
    if it, ok := m.store[key]; ok && len(it.value) > 0 {
        // Simple increment for testing
    }
    val++
    m.store[key] = item{value: []byte{byte(val)}}
    return val, nil
}

func (m *MemoryCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    it, ok := m.store[key]
    if !ok {
        return cache.ErrMiss{}
    }
    it.expires = time.Now().Add(ttl)
    m.store[key] = it
    return nil
}

func (m *MemoryCache) Ping(ctx context.Context) error {
    return nil
}

func (m *MemoryCache) Close() error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.store = nil
    return nil
}
