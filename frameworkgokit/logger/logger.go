package logger

import (
    "context"
    "log/slog"
    "os"
)

type Config struct {
    Level  string `yaml:"level" validate:"oneof=debug info warn error"`
    Format string `yaml:"format" validate:"oneof=json text"`
}

type Logger struct {
    *slog.Logger
    service string
    env     string
}

type contextKey string

const loggerKey contextKey = "logger"

func New(cfg Config, service, env string) *Logger {
    var level slog.Level
    switch cfg.Level {
    case "debug":
        level = slog.LevelDebug
    case "info":
        level = slog.LevelInfo
    case "warn":
        level = slog.LevelWarn
    case "error":
        level = slog.LevelError
    }

    opts := &slog.HandlerOptions{Level: level}
    var handler slog.Handler
    if cfg.Format == "json" {
        handler = slog.NewJSONHandler(os.Stdout, opts)
    } else {
        handler = slog.NewTextHandler(os.Stdout, opts)
    }

    slogger := slog.New(handler).With(
        slog.String("service", service),
        slog.String("env", env),
    )

    return &Logger{Logger: slogger, service: service, env: env}
}

func (l *Logger) WithRequestID(requestID string) *Logger {
    return &Logger{Logger: l.With(slog.String("request_id", requestID)), service: l.service, env: l.env}
}

func (l *Logger) WithTraceID(traceID string) *Logger {
    return &Logger{Logger: l.With(slog.String("trace_id", traceID)), service: l.service, env: l.env}
}

func ContextWithLogger(ctx context.Context, l *Logger) context.Context {
    return context.WithValue(ctx, loggerKey, l)
}

func FromContext(ctx context.Context) *Logger {
    if l, ok := ctx.Value(loggerKey).(*Logger); ok {
        return l
    }
    return nil
}
