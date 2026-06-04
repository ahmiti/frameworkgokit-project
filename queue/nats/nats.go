package nats

import (
    "context"
    "encoding/json"

    "github.com/corg/frameworkgokit/pkg/queue"
    "github.com/nats-io/nats.go"
)

type NATSQueue struct {
    conn *nats.Conn
}

func init() {
    queue.Register("nats", New)
}

func New(ctx context.Context, dsn string) (queue.Queue, error) {
    conn, err := nats.Connect(dsn)
    if err != nil {
        return nil, err
    }
    return &NATSQueue{conn: conn}, nil
}

func (n *NATSQueue) Publish(ctx context.Context, msg queue.Message) error {
    data, err := json.Marshal(msg.Value)
    if err != nil {
        return err
    }
    return n.conn.Publish(msg.Topic, data)
}

func (n *NATSQueue) Subscribe(ctx context.Context, topic, group string, handler queue.Handler) error {
    _, err := n.conn.QueueSubscribe(topic, group, func(m *nats.Msg) {
        qMsg := queue.Message{
            Topic: m.Subject,
            Value: m.Data,
        }
        _ = handler(ctx, qMsg)
    })
    return err
}

func (n *NATSQueue) Close() error {
    n.conn.Close()
    return nil
}
