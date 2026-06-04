package postgres

import (
    "context"
    "database/sql"

    "github.com/corg/frameworkgokit/db"
    _ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresDB struct {
    db *sql.DB
}

func init() {
    db.Register("postgres", New)
}

func New(ctx context.Context, dsn string) (db.DB, error) {
    sqlDB, err := sql.Open("pgx", dsn)
    if err != nil {
        return nil, err
    }
    if err := sqlDB.PingContext(ctx); err != nil {
        return nil, err
    }
    return &PostgresDB{db: sqlDB}, nil
}

func (p *PostgresDB) Ping(ctx context.Context) error {
    return p.db.PingContext(ctx)
}

func (p *PostgresDB) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    result, err := p.db.ExecContext(ctx, query, args...)
    if err != nil {
        return 0, err
    }
    return result.RowsAffected()
}

func (p *PostgresDB) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return p.db.QueryContext(ctx, query, args...)
}

func (p *PostgresDB) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return p.db.QueryRowContext(ctx, query, args...)
}

func (p *PostgresDB) Begin(ctx context.Context) (db.Tx, error) {
    tx, err := p.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, err
    }
    return &postgresTx{tx: tx}, nil
}

func (p *PostgresDB) Close() error {
    return p.db.Close()
}

type postgresTx struct {
    tx *sql.Tx
}

func (t *postgresTx) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    result, err := t.tx.ExecContext(ctx, query, args...)
    if err != nil {
        return 0, err
    }
    return result.RowsAffected()
}

func (t *postgresTx) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return t.tx.QueryContext(ctx, query, args...)
}

func (t *postgresTx) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return t.tx.QueryRowContext(ctx, query, args...)
}

func (t *postgresTx) Commit() error {
    return t.tx.Commit()
}

func (t *postgresTx) Rollback() error {
    return t.tx.Rollback()
}
