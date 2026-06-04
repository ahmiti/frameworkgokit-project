package cache

import (
    "context"
    "time"
)

// Cache is the interface that all cache drivers must implement
type Cache interface {
    Get(ctx context.Context, key string) ([]byte, error)
    Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
    Del(ctx context.Context, keys ...string) error
    Exists(ctx context.Context, key string) (bool, error)
    Incr(ctx context.Context, key string) (int64, error)
    Expire(ctx context.Context, key string, ttl time.Duration) error
    Ping(ctx context.Context) error
    Close() error
}

// ErrMiss is returned when a key is not found in cache
type ErrMiss struct{}

func (e ErrMiss) Error() string { return "cache: key not found" }
