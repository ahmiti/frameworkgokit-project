package awssecretsmanager

import (
    "context"
    "encoding/json"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
    "github.com/corg/frameworkgokit/pkg/secrets"
)

type AWSSecretsManager struct {
    client *secretsmanager.Client
}

func init() {
    secrets.Register("aws-secrets-manager", New)
}

func New(ctx context.Context, dsn string) (secrets.Secrets, error) {
    cfg, err := config.LoadDefaultConfig(ctx)
    if err != nil {
        return nil, err
    }
    client := secretsmanager.NewFromConfig(cfg)
    return &AWSSecretsManager{client: client}, nil
}

func (a *AWSSecretsManager) Get(ctx context.Context, key string) (string, error) {
    input := &secretsmanager.GetSecretValueInput{
        SecretId: aws.String(key),
    }
    result, err := a.client.GetSecretValue(ctx, input)
    if err != nil {
        return "", err
    }
    if result.SecretString != nil {
        return *result.SecretString, nil
    }
    return "", nil
}

func (a *AWSSecretsManager) Close() error {
    return nil
}
