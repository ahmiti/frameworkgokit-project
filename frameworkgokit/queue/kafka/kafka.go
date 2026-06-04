package kafka

import (
    "context"
    "sync"

    "github.com/corg/frameworkgokit/queue"
    "github.com/segmentio/kafka-go"
)

type KafkaQueue struct {
    writer  *kafka.Writer
    readers map[string]*kafka.Reader
    mu      sync.RWMutex
    brokers []string
}

func init() {
    queue.Register("kafka", New)
}

// New creates a new Kafka queue connection
func New(ctx context.Context, dsn string) (queue.Queue, error) {
    brokers := []string{dsn}
    writer := &kafka.Writer{
        Addr:     kafka.TCP(brokers...),
        Balancer: &kafka.LeastBytes{},
    }
    return &KafkaQueue{
        writer:  writer,
        readers: make(map[string]*kafka.Reader),
        brokers: brokers,
    }, nil
}

func (k *KafkaQueue) Publish(ctx context.Context, msg queue.Message) error {
    return k.writer.WriteMessages(ctx, kafka.Message{
        Topic:   msg.Topic,
        Key:     []byte(msg.Key),
        Value:   msg.Value,
        Headers: k.headersToKafka(msg.Headers),
    })
}

func (k *KafkaQueue) Subscribe(ctx context.Context, topic, group string, handler queue.Handler) error {
    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers: k.brokers,
        Topic:   topic,
        GroupID: group,
    })

    k.mu.Lock()
    k.readers[topic+group] = reader
    k.mu.Unlock()

    go func() {
        defer reader.Close()
        for {
            select {
            case <-ctx.Done():
                return
            default:
                msg, err := reader.ReadMessage(ctx)
                if err != nil {
                    continue
                }
                qMsg := queue.Message{
                    Topic:   msg.Topic,
                    Key:     string(msg.Key),
                    Value:   msg.Value,
                    Headers: k.headersFromKafka(msg.Headers),
                }
                _ = handler(ctx, qMsg)
            }
        }
    }()
    return nil
}

func (k *KafkaQueue) Close() error {
    k.mu.Lock()
    defer k.mu.Unlock()
    for _, reader := range k.readers {
        reader.Close()
    }
    return k.writer.Close()
}

func (k *KafkaQueue) headersToKafka(headers map[string]string) []kafka.Header {
    result := make([]kafka.Header, 0, len(headers))
    for k, v := range headers {
        result = append(result, kafka.Header{Key: k, Value: []byte(v)})
    }
    return result
}

func (k *KafkaQueue) headersFromKafka(headers []kafka.Header) map[string]string {
    result := make(map[string]string)
    for _, h := range headers {
        result[h.Key] = string(h.Value)
    }
    return result
}
