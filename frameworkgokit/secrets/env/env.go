package env

import (
    "context"
    "os"

    "github.com/corg/frameworkgokit/secrets"
)

type EnvSecrets struct{}

func init() {
    secrets.Register("env", New)
}

// New creates a new environment variables secrets driver
func New(ctx context.Context, dsn string) (secrets.Secrets, error) {
    return &EnvSecrets{}, nil
}

func (e *EnvSecrets) Get(ctx context.Context, key string) (string, error) {
    return os.Getenv(key), nil
}

func (e *EnvSecrets) Close() error {
    return nil
}
