package vault

import (
    "context"
    "fmt"

    "github.com/corg/frameworkgokit/pkg/secrets"
    vault "github.com/hashicorp/vault/api"
)

type VaultSecrets struct {
    client *vault.Client
    path   string
}

func init() {
    secrets.Register("vault", New)
}

func New(ctx context.Context, dsn string) (secrets.Secrets, error) {
    client, err := vault.NewClient(vault.DefaultConfig())
    if err != nil {
        return nil, err
    }
    client.SetAddress(dsn)
    return &VaultSecrets{client: client, path: "secret/data"}, nil
}

func (v *VaultSecrets) Get(ctx context.Context, key string) (string, error) {
    secret, err := v.client.Logical().ReadWithContext(ctx, v.path+"/"+key)
    if err != nil {
        return "", err
    }
    if secret == nil {
        return "", fmt.Errorf("secret not found: %s", key)
    }
    data, ok := secret.Data["data"].(map[string]interface{})
    if !ok {
        return "", fmt.Errorf("invalid secret format")
    }
    if val, ok := data[key]; ok {
        return fmt.Sprintf("%v", val), nil
    }
    return "", fmt.Errorf("key not found in secret")
}

func (v *VaultSecrets) Close() error {
    return nil
}
