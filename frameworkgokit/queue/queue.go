package queue

import (
    "context"
)

// Message represents a message to be published or consumed
type Message struct {
    Topic   string
    Key     string
    Value   []byte
    Headers map[string]string
}

// Handler is the function signature for message processors
type Handler func(ctx context.Context, msg Message) error

// Queue is the interface that all queue drivers must implement
type Queue interface {
    Publish(ctx context.Context, msg Message) error
    Subscribe(ctx context.Context, topic, group string, handler Handler) error
    Close() error
}
