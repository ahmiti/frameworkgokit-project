package db

import (
    "context"
)

// DB is the interface that all database drivers must implement
type DB interface {
    Ping(ctx context.Context) error
    Exec(ctx context.Context, query string, args ...interface{}) (int64, error)
    Query(ctx context.Context, query string, args ...interface{}) (Rows, error)
    QueryRow(ctx context.Context, query string, args ...interface{}) Row
    Begin(ctx context.Context) (Tx, error)
    Close() error
}

// Tx represents a database transaction
type Tx interface {
    Exec(ctx context.Context, query string, args ...interface{}) (int64, error)
    Query(ctx context.Context, query string, args ...interface{}) (Rows, error)
    QueryRow(ctx context.Context, query string, args ...interface{}) Row
    Commit() error
    Rollback() error
}

// Rows is the interface for query result rows
type Rows interface {
    Next() bool
    Scan(dest ...interface{}) error
    Close() error
    Err() error
}

// Row is the interface for a single row result
type Row interface {
    Scan(dest ...interface{}) error
}
