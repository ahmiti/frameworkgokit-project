package memcached

import (
    "context"
    "time"

    "github.com/bradfitz/gomemcache/memcache"
    "github.com/corg/frameworkgokit/pkg/cache"
)

type MemcachedCache struct {
    client *memcache.Client
}

func init() {
    cache.Register("memcached", New)
}

func New(ctx context.Context, dsn string) (cache.Cache, error) {
    client := memcache.New(dsn)
    if err := client.Ping(); err != nil {
        return nil, err
    }
    return &MemcachedCache{client: client}, nil
}

func (m *MemcachedCache) Get(ctx context.Context, key string) ([]byte, error) {
    item, err := m.client.Get(key)
    if err == memcache.ErrCacheMiss {
        return nil, cache.ErrMiss{}
    }
    if err != nil {
        return nil, err
    }
    return item.Value, nil
}

func (m *MemcachedCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
    return m.client.Set(&memcache.Item{
        Key:        key,
        Value:      value,
        Expiration: int32(ttl.Seconds()),
    })
}

func (m *MemcachedCache) Del(ctx context.Context, keys ...string) error {
    return m.client.DeleteMulti(keys)
}

func (m *MemcachedCache) Exists(ctx context.Context, key string) (bool, error) {
    _, err := m.client.Get(key)
    if err == memcache.ErrCacheMiss {
        return false, nil
    }
    return err == nil, err
}

func (m *MemcachedCache) Incr(ctx context.Context, key string) (int64, error) {
    return m.client.Increment(key, 1)
}

func (m *MemcachedCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
    return m.client.Touch(key, int32(ttl.Seconds()))
}

func (m *MemcachedCache) Ping(ctx context.Context) error {
    return m.client.Ping()
}

func (m *MemcachedCache) Close() error {
    return nil
}
EOFcat > cache/memcached/memcached.go << 'EOF'
package memcached

import (
    "context"
    "time"

    "github.com/bradfitz/gomemcache/memcache"
    "github.com/corg/frameworkgokit/pkg/cache"
)

type MemcachedCache struct {
    client *memcache.Client
}

func init() {
    cache.Register("memcached", New)
}

func New(ctx context.Context, dsn string) (cache.Cache, error) {
    client := memcache.New(dsn)
    if err := client.Ping(); err != nil {
        return nil, err
    }
    return &MemcachedCache{client: client}, nil
}

func (m *MemcachedCache) Get(ctx context.Context, key string) ([]byte, error) {
    item, err := m.client.Get(key)
    if err == memcache.ErrCacheMiss {
        return nil, cache.ErrMiss{}
    }
    if err != nil {
        return nil, err
    }
    return item.Value, nil
}

func (m *MemcachedCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
    return m.client.Set(&memcache.Item{
        Key:        key,
        Value:      value,
        Expiration: int32(ttl.Seconds()),
    })
}

func (m *MemcachedCache) Del(ctx context.Context, keys ...string) error {
    return m.client.DeleteMulti(keys)
}

func (m *MemcachedCache) Exists(ctx context.Context, key string) (bool, error) {
    _, err := m.client.Get(key)
    if err == memcache.ErrCacheMiss {
        return false, nil
    }
    return err == nil, err
}

func (m *MemcachedCache) Incr(ctx context.Context, key string) (int64, error) {
    return m.client.Increment(key, 1)
}

func (m *MemcachedCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
    return m.client.Touch(key, int32(ttl.Seconds()))
}

func (m *MemcachedCache) Ping(ctx context.Context) error {
    return m.client.Ping()
}

func (m *MemcachedCache) Close() error {
    return nil
}
