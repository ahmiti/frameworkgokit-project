package cron

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/corg/frameworkgokit/logger"
    "github.com/corg/frameworkgokit/observability"
    "github.com/robfig/cron/v3"
    "go.opentelemetry.io/otel/trace"
)

// Job represents a scheduled job
type Job struct {
    Name     string
    Schedule string
    Func     func(ctx context.Context) error
}

// Scheduler manages scheduled cron jobs
type Scheduler struct {
    cron    *cron.Cron
    jobs    []Job
    logger  *logger.Logger
    running bool
}

// New creates a new cron scheduler
func New(log *logger.Logger) *Scheduler {
    return &Scheduler{
        cron:   cron.New(cron.WithSeconds()),
        jobs:   make([]Job, 0),
        logger: log,
    }
}

// Register adds a new job to the scheduler
func (s *Scheduler) Register(name, schedule string, fn func(ctx context.Context) error) {
    s.jobs = append(s.jobs, Job{
        Name:     name,
        Schedule: schedule,
        Func:     fn,
    })
}

// Start starts the cron scheduler and waits for shutdown signal
func (s *Scheduler) Start(ctx context.Context) error {
    for _, job := range s.jobs {
        wrappedFunc := s.wrapJob(job)
        _, err := s.cron.AddFunc(job.Schedule, wrappedFunc)
        if err != nil {
            return fmt.Errorf("failed to register job %s: %w", job.Name, err)
        }
        s.logger.Info("registered cron job",
            "job", job.Name,
            "schedule", job.Schedule)
    }

    s.cron.Start()
    s.running = true
    s.logger.Info("cron scheduler started", "jobs", len(s.jobs))

    // Wait for shutdown signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    s.logger.Info("shutting down cron scheduler")
    s.running = false
    stopCtx := s.cron.Stop()
    <-stopCtx.Done()

    return nil
}

// wrapJob adds tracing and logging to a job
func (s *Scheduler) wrapJob(job Job) func() {
    return func() {
        ctx, span := observability.StartSpan(context.Background(), "cron."+job.Name,
            trace.WithAttributes(
                observability.String("job", job.Name),
            ))
        defer span.End()

        s.logger.Info("starting cron job", "job", job.Name)

        start := time.Now()
        err := job.Func(ctx)
        duration := time.Since(start)

        if err != nil {
            observability.AddEvent(span, "job.failed",
                observability.String("error", err.Error()))
            s.logger.Error("cron job failed",
                "job", job.Name,
                "duration_ms", duration.Milliseconds(),
                "error", err)
        } else {
            observability.AddEvent(span, "job.completed")
            s.logger.Info("cron job completed",
                "job", job.Name,
                "duration_ms", duration.Milliseconds())
        }
    }
}
