package httpclient

import (
    "context"
    "net/http"
    "time"

    "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Client struct {
    *http.Client
}

type Config struct {
    Timeout time.Duration
}

func New(cfg Config) *Client {
    transport := otelhttp.NewTransport(http.DefaultTransport)
    
    client := &http.Client{
        Transport: transport,
        Timeout:   cfg.Timeout,
    }
    
    return &Client{Client: client}
}

func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    req = req.WithContext(ctx)
    return c.Client.Do(req)
}

func (c *Client) Get(ctx context.Context, url string) (*http.Response, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    return c.Do(ctx, req)
}

func (c *Client) Post(ctx context.Context, url, contentType string, body interface{}) (*http.Response, error) {
    // Implementation simplifiée
    req, _ := http.NewRequestWithContext(ctx, "POST", url, nil)
    return c.Do(ctx, req)
}
