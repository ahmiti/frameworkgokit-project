package rabbitmq

import (
    "context"
    "encoding/json"

    "github.com/corg/frameworkgokit/pkg/queue"
    amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQQueue struct {
    conn    *amqp.Connection
    channel *amqp.Channel
}

func init() {
    queue.Register("rabbitmq", New)
}

func New(ctx context.Context, dsn string) (queue.Queue, error) {
    conn, err := amqp.Dial(dsn)
    if err != nil {
        return nil, err
    }
    ch, err := conn.Channel()
    if err != nil {
        return nil, err
    }
    return &RabbitMQQueue{conn: conn, channel: ch}, nil
}

func (r *RabbitMQQueue) Publish(ctx context.Context, msg queue.Message) error {
    return r.channel.PublishWithContext(ctx,
        msg.Topic, "", false, false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        msg.Value,
        })
}

func (r *RabbitMQQueue) Subscribe(ctx context.Context, topic, group string, handler queue.Handler) error {
    _, err := r.channel.QueueDeclare(topic, true, false, false, false, nil)
    if err != nil {
        return err
    }
    msgs, err := r.channel.Consume(topic, group, true, false, false, false, nil)
    if err != nil {
        return err
    }
    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            case d, ok := <-msgs:
                if !ok {
                    return
                }
                qMsg := queue.Message{
                    Topic: topic,
                    Value: d.Body,
                }
                _ = handler(ctx, qMsg)
            }
        }
    }()
    return nil
}

func (r *RabbitMQQueue) Close() error {
    r.channel.Close()
    return r.conn.Close()
}
