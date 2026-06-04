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
    body, err := json.Marshal(msg.Value)
    if err != nil {
        return err
    }
    return r.channel.PublishWithContext(ctx,
        msg.Topic, "", false, false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        body,
            Headers:     r.headersToAMQP(msg.Headers),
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
                    Topic:   topic,
                    Key:     d.MessageId,
                    Value:   d.Body,
                    Headers: r.headersFromAMQP(d.Headers),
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

func (r *RabbitMQQueue) headersToAMQP(headers map[string]string) amqp.Table {
    result := make(amqp.Table)
    for k, v := range headers {
        result[k] = v
    }
    return result
}

func (r *RabbitMQQueue) headersFromAMQP(table amqp.Table) map[string]string {
    result := make(map[string]string)
    for k, v := range table {
        if s, ok := v.(string); ok {
            result[k] = s
        }
    }
    return result
}
