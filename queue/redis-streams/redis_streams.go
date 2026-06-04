package redisstreams

import (
    "context"
    "encoding/json"
    "time"

    "github.com/corg/frameworkgokit/pkg/queue"
    "github.com/redis/go-redis/v9"
)

type RedisStreamsQueue struct {
    client *redis.Client
}

func init() {
    queue.Register("redis-streams", New)
}

func New(ctx context.Context, dsn string) (queue.Queue, error) {
    opt, err := redis.ParseURL(dsn)
    if err != nil {
        return nil, err
    }
    client := redis.NewClient(opt)
    if err := client.Ping(ctx).Err(); err != nil {
        return nil, err
    }
    return &RedisStreamsQueue{client: client}, nil
}

func (r *RedisStreamsQueue) Publish(ctx context.Context, msg queue.Message) error {
    data, err := json.Marshal(msg.Value)
    if err != nil {
        return err
    }
    return r.client.XAdd(ctx, &redis.XAddArgs{
        Stream: msg.Topic,
        Values: map[string]interface{}{"data": data},
    }).Err()
}

func (r *RedisStreamsQueue) Subscribe(ctx context.Context, topic, group string, handler queue.Handler) error {
    // Create consumer group if not exists
    err := r.client.XGroupCreateMkStream(ctx, topic, group, "0").Err()
    if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
        return err
    }
    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            default:
                streams, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
                    Group:    group,
                    Consumer: group + "-consumer",
                    Streams:  []string{topic, ">"},
                    Count:    1,
                    Block:    0,
                }).Result()
                if err != nil || len(streams) == 0 {
                    continue
                }
                for _, stream := range streams {
                    for _, msg := range stream.Messages {
                        var data []byte
                        if val, ok := msg.Values["data"]; ok {
                            data, _ = json.Marshal(val)
                        }
                        qMsg := queue.Message{
                            Topic: topic,
                            Value: data,
                        }
                        _ = handler(ctx, qMsg)
                        r.client.XAck(ctx, topic, group, msg.ID)
                    }
                }
            }
        }
    }()
    return nil
}

func (r *RedisStreamsQueue) Close() error {
    return r.client.Close()
}
