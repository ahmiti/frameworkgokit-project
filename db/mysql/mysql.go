package mysql

import (
    "context"
    "database/sql"

    "github.com/corg/frameworkgokit/pkg/db"
    _ "github.com/go-sql-driver/mysql"
)

type MySQLDB struct {
    db *sql.DB
}

func init() {
    db.Register("mysql", New)
}

func New(ctx context.Context, dsn string) (db.DB, error) {
    sqlDB, err := sql.Open("mysql", dsn)
    if err != nil {
        return nil, err
    }
    if err := sqlDB.PingContext(ctx); err != nil {
        return nil, err
    }
    return &MySQLDB{db: sqlDB}, nil
}

func (m *MySQLDB) Ping(ctx context.Context) error {
    return m.db.PingContext(ctx)
}

func (m *MySQLDB) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    result, err := m.db.ExecContext(ctx, query, args...)
    if err != nil {
        return 0, err
    }
    return result.RowsAffected()
}

func (m *MySQLDB) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return m.db.QueryContext(ctx, query, args...)
}

func (m *MySQLDB) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return m.db.QueryRowContext(ctx, query, args...)
}

func (m *MySQLDB) Begin(ctx context.Context) (db.Tx, error) {
    return m.db.BeginTx(ctx, nil)
}

func (m *MySQLDB) Close() error {
    return m.db.Close()
}
