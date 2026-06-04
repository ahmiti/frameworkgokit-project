package memory

import (
    "context"
    "sync"

    "github.com/corg/frameworkgokit/db"
)

type MemoryDB struct {
    mu    sync.RWMutex
    data  map[string]map[string]interface{}
}

func init() {
    db.Register("memory", New)
}

// New creates a new in-memory database (for testing only)
func New(ctx context.Context, dsn string) (db.DB, error) {
    return &MemoryDB{
        data: make(map[string]map[string]interface{}),
    }, nil
}

func (m *MemoryDB) Ping(ctx context.Context) error {
    return nil
}

func (m *MemoryDB) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    return 0, nil
}

func (m *MemoryDB) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return nil, nil
}

func (m *MemoryDB) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return nil
}

func (m *MemoryDB) Begin(ctx context.Context) (db.Tx, error) {
    return &MemoryTx{db: m}, nil
}

func (m *MemoryDB) Close() error {
    return nil
}

type MemoryTx struct {
    db *MemoryDB
}

func (t *MemoryTx) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    return 0, nil
}

func (t *MemoryTx) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return nil, nil
}

func (t *MemoryTx) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return nil
}

func (t *MemoryTx) Commit() error {
    return nil
}

func (t *MemoryTx) Rollback() error {
    return nil
}
