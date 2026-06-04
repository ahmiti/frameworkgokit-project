package observability

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // HTTP Metrics
    HTTPRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "route", "status"},
    )

    HTTPRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "route"},
    )

    HTTPRequestsInFlight = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "http_requests_in_flight",
            Help: "Current number of HTTP requests being processed",
        },
    )

    // Database Metrics
    DBPoolOpenConnections = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "db_pool_open_connections",
            Help: "Number of open database connections",
        },
        []string{"driver"},
    )

    DBQueryDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "db_query_duration_seconds",
            Help:    "Database query duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"operation"},
    )

    // Cache Metrics
    CacheHitsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "cache_hits_total",
            Help: "Total number of cache hits",
        },
        []string{"cache"},
    )

    CacheMissesTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "cache_misses_total",
            Help: "Total number of cache misses",
        },
        []string{"cache"},
    )

    // Queue Metrics
    QueueMessagesPublishedTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "queue_messages_published_total",
            Help: "Total number of published messages",
        },
        []string{"topic"},
    )

    QueueMessagesConsumedTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "queue_messages_consumed_total",
            Help: "Total number of consumed messages",
        },
        []string{"topic", "group"},
    )
)

// RecordHTTPRequest records an HTTP request metric
func RecordHTTPRequest(method, route, status string, duration float64) {
    HTTPRequestsTotal.WithLabelValues(method, route, status).Inc()
    HTTPRequestDuration.WithLabelValues(method, route).Observe(duration)
}
