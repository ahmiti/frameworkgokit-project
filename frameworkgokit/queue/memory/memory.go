package memory

import (
    "context"
    "sync"

    "github.com/corg/frameworkgokit/queue"
)

type MemoryQueue struct {
    mu       sync.RWMutex
    messages chan queue.Message
    handlers map[string]queue.Handler
}

func init() {
    queue.Register("memory", New)
}

// New creates a new in-memory queue (for testing)
func New(ctx context.Context, dsn string) (queue.Queue, error) {
    return &MemoryQueue{
        messages: make(chan queue.Message, 1000),
        handlers: make(map[string]queue.Handler),
    }, nil
}

func (m *MemoryQueue) Publish(ctx context.Context, msg queue.Message) error {
    select {
    case m.messages <- msg:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

func (m *MemoryQueue) Subscribe(ctx context.Context, topic, group string, handler queue.Handler) error {
    key := topic + ":" + group
    m.mu.Lock()
    m.handlers[key] = handler
    m.mu.Unlock()

    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            case msg := <-m.messages:
                if msg.Topic == topic {
                    _ = handler(ctx, msg)
                }
            }
        }
    }()
    return nil
}

func (m *MemoryQueue) Close() error {
    close(m.messages)
    return nil
}
