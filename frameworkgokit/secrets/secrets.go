package secrets

import (
    "context"
)

// Secrets is the interface that all secrets drivers must implement
type Secrets interface {
    Get(ctx context.Context, key string) (string, error)
    Close() error
}
