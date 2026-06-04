package observability

import (
    "context"

    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/sdk/resource"
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
    "go.opentelemetry.io/otel/trace"
)

// TracingConfig holds the configuration for distributed tracing
type TracingConfig struct {
    Endpoint    string
    SampleRate  float64
    ServiceName string
    Environment string
}

// InitTracing initializes OpenTelemetry tracing
func InitTracing(ctx context.Context, cfg TracingConfig) (func(), error) {
    exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint(cfg.Endpoint),
        otlptracegrpc.WithInsecure(),
    )
    if err != nil {
        return nil, err
    }

    var sampler sdktrace.Sampler
    if cfg.SampleRate >= 1.0 {
        sampler = sdktrace.AlwaysSample()
    } else if cfg.SampleRate <= 0 {
        sampler = sdktrace.NeverSample()
    } else {
        sampler = sdktrace.TraceIDRatioBased(cfg.SampleRate)
    }

    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithSampler(sampler),
        sdktrace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceName(cfg.ServiceName),
            attribute.String("environment", cfg.Environment),
        )),
    )

    otel.SetTracerProvider(tp)

    return func() {
        tp.Shutdown(ctx)
    }, nil
}

// StartSpan starts a new span with the given name
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
    tracer := otel.Tracer("frameworkgokit")
    return tracer.Start(ctx, name, opts...)
}

// AddEvent adds an event to a span
func AddEvent(span trace.Span, name string, attrs ...attribute.KeyValue) {
    span.AddEvent(name, trace.WithAttributes(attrs...))
}

// SetAttributes sets attributes on a span
func SetAttributes(span trace.Span, attrs ...attribute.KeyValue) {
    span.SetAttributes(attrs...)
}

// Helper functions for common attribute types
func String(key, value string) attribute.KeyValue {
    return attribute.String(key, value)
}

func Int(key string, value int) attribute.KeyValue {
    return attribute.Int(key, value)
}

func Bool(key string, value bool) attribute.KeyValue {
    return attribute.Bool(key, value)
}
