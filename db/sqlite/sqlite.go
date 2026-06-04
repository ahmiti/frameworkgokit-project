package sqlite

import (
    "context"
    "database/sql"

    "github.com/corg/frameworkgokit/pkg/db"
    _ "github.com/mattn/go-sqlite3"
)

type SQLiteDB struct {
    db *sql.DB
}

func init() {
    db.Register("sqlite", New)
}

func New(ctx context.Context, dsn string) (db.DB, error) {
    sqlDB, err := sql.Open("sqlite3", dsn)
    if err != nil {
        return nil, err
    }
    if err := sqlDB.PingContext(ctx); err != nil {
        return nil, err
    }
    return &SQLiteDB{db: sqlDB}, nil
}

func (s *SQLiteDB) Ping(ctx context.Context) error {
    return s.db.PingContext(ctx)
}

func (s *SQLiteDB) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    result, err := s.db.ExecContext(ctx, query, args...)
    if err != nil {
        return 0, err
    }
    return result.RowsAffected()
}

func (s *SQLiteDB) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return s.db.QueryContext(ctx, query, args...)
}

func (s *SQLiteDB) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return s.db.QueryRowContext(ctx, query, args...)
}

func (s *SQLiteDB) Begin(ctx context.Context) (db.Tx, error) {
    return s.db.BeginTx(ctx, nil)
}

func (s *SQLiteDB) Close() error {
    return s.db.Close()
}
