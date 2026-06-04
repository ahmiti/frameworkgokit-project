package worker

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "sync"
    "syscall"
    "time"

    "github.com/corg/frameworkgokit/logger"
    "github.com/corg/frameworkgokit/observability"
    "github.com/corg/frameworkgokit/queue"
    "go.opentelemetry.io/otel/trace"
)

// Config holds the worker configuration
type Config struct {
    DrainTimeout  time.Duration `yaml:"drain_timeout"`
    Concurrency   int           `yaml:"concurrency"`
    MaxRetries    int           `yaml:"max_retries"`
    RetryBackoff  time.Duration `yaml:"retry_backoff"`
}

// Worker represents a background task processor
type Worker struct {
    queue     queue.Queue
    cfg       Config
    logger    *logger.Logger
    handlers  map[string]HandlerConfig
    wg        sync.WaitGroup
    mu        sync.RWMutex
    stopping  bool
}

// HandlerConfig holds configuration for a message handler
type HandlerConfig struct {
    Topic       string
    Group       string
    Handler     queue.Handler
    Concurrency int
}

// New creates a new worker
func New(q queue.Queue, cfg Config, log *logger.Logger) *Worker {
    if cfg.Concurrency <= 0 {
        cfg.Concurrency = 1
    }
    if cfg.MaxRetries <= 0 {
        cfg.MaxRetries = 3
    }
    if cfg.RetryBackoff <= 0 {
        cfg.RetryBackoff = time.Second
    }
    if cfg.DrainTimeout <= 0 {
        cfg.DrainTimeout = 30 * time.Second
    }

    return &Worker{
        queue:    q,
        cfg:      cfg,
        logger:   log,
        handlers: make(map[string]HandlerConfig),
    }
}

// Register registers a message handler with default concurrency
func (w *Worker) Register(topic, group string, handler queue.Handler) {
    w.RegisterWithConcurrency(topic, group, handler, w.cfg.Concurrency)
}

// RegisterWithConcurrency registers a message handler with specific concurrency
func (w *Worker) RegisterWithConcurrency(topic, group string, handler queue.Handler, concurrency int) {
    w.mu.Lock()
    defer w.mu.Unlock()

    key := topic + ":" + group
    w.handlers[key] = HandlerConfig{
        Topic:       topic,
        Group:       group,
        Handler:     w.wrapHandler(handler),
        Concurrency: concurrency,
    }
}

// wrapHandler adds retry and tracing logic to a handler
func (w *Worker) wrapHandler(h queue.Handler) queue.Handler {
    return func(ctx context.Context, msg queue.Message) error {
        ctx, span := observability.StartSpan(ctx, "worker.process",
            trace.WithAttributes(
                observability.String("topic", msg.Topic),
                observability.String("key", msg.Key),
            ))
        defer span.End()

        var lastErr error
        for attempt := 0; attempt <= w.cfg.MaxRetries; attempt++ {
            if attempt > 0 {
                select {
                case <-ctx.Done():
                    return ctx.Err()
                case <-time.After(w.cfg.RetryBackoff * time.Duration(attempt)):
                }
                w.logger.Warn("retrying message",
                    "topic", msg.Topic,
                    "key", msg.Key,
                    "attempt", attempt,
                    "max_retries", w.cfg.MaxRetries,
                    "error", lastErr)
            }

            err := h(ctx, msg)
            if err == nil {
                observability.AddEvent(span, "message.processed.success")
                return nil
            }
            lastErr = err
        }

        observability.AddEvent(span, "message.processed.failure",
            observability.String("error", lastErr.Error()))
        w.logger.Error("message processing failed after retries",
            "topic", msg.Topic,
            "key", msg.Key,
            "error", lastErr)

        return lastErr
    }
}

// Start starts the worker and waits for shutdown signal
func (w *Worker) Start(ctx context.Context) error {
    w.mu.RLock()
    handlers := make([]HandlerConfig, 0, len(w.handlers))
    for _, h := range w.handlers {
        handlers = append(handlers, h)
    }
    w.mu.RUnlock()

    if len(handlers) == 0 {
        return fmt.Errorf("no handlers registered")
    }

    // Start each handler with its concurrency level
    for _, hc := range handlers {
        for i := 0; i < hc.Concurrency; i++ {
            w.wg.Add(1)
            go func(hc HandlerConfig, workerID int) {
                defer w.wg.Done()
                w.logger.Info("starting worker",
                    "topic", hc.Topic,
                    "group", hc.Group,
                    "worker_id", workerID)

                err := w.queue.Subscribe(ctx, hc.Topic, hc.Group, hc.Handler)
                if err != nil && err != context.Canceled {
                    w.logger.Error("worker subscription error",
                        "topic", hc.Topic,
                        "group", hc.Group,
                        "error", err)
                }
            }(hc, i)
        }
    }

    // Wait for shutdown signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    w.logger.Info("shutting down worker gracefully")
    w.stopping = true

    // Allow in-flight messages to complete
    shutdownCtx, cancel := context.WithTimeout(ctx, w.cfg.DrainTimeout)
    defer cancel()

    <-shutdownCtx.Done()
    w.wg.Wait()

    return w.queue.Close()
}
