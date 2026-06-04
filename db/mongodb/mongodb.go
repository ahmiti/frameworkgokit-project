package mongodb

import (
    "context"

    "github.com/corg/frameworkgokit/pkg/db"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
    client *mongo.Client
    db     *mongo.Database
}

func init() {
    db.Register("mongodb", New)
}

func New(ctx context.Context, dsn string) (db.DB, error) {
    client, err := mongo.Connect(ctx, options.Client().ApplyURI(dsn))
    if err != nil {
        return nil, err
    }
    if err := client.Ping(ctx, nil); err != nil {
        return nil, err
    }
    return &MongoDB{client: client}, nil
}

func (m *MongoDB) Ping(ctx context.Context) error {
    return m.client.Ping(ctx, nil)
}

func (m *MongoDB) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
    return 0, nil
}

func (m *MongoDB) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
    return nil, nil
}

func (m *MongoDB) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
    return nil
}

func (m *MongoDB) Begin(ctx context.Context) (db.Tx, error) {
    return nil, nil
}

func (m *MongoDB) Close() error {
    return m.client.Disconnect(context.Background())
}
