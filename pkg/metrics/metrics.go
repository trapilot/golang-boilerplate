package metrics

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go-web-app/pkg/config"
	"go-web-app/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Provider represents different metrics providers
type Provider string

const (
	PrometheusProvider Provider = "prometheus"
	DatadogProvider    Provider = "datadog"
	NoOpProvider       Provider = "noop"
)

// Metrics interface defines the contract for metrics collection
type Metrics interface {
	// Counter operations
	IncrementCounter(name string, labels map[string]string)
	IncrementCounterBy(name string, value float64, labels map[string]string)

	// Gauge operations
	SetGauge(name string, value float64, labels map[string]string)
	IncrementGauge(name string, labels map[string]string)
	DecrementGauge(name string, labels map[string]string)

	// Histogram operations
	RecordHistogram(name string, value float64, labels map[string]string)
	RecordDuration(name string, duration time.Duration, labels map[string]string)

	// Summary operations
	RecordSummary(name string, value float64, labels map[string]string)

	// HTTP metrics
	RecordHTTPRequest(method, path string, statusCode int, duration time.Duration)
	RecordHTTPRequestSize(method, path string, size int64)
	RecordHTTPResponseSize(method, path string, size int64)

	// Database metrics
	RecordDatabaseQuery(operation, table string, duration time.Duration, success bool)
	RecordDatabaseConnection(database string, active, idle int)

	// Cache metrics
	RecordCacheOperation(operation string, hit bool, duration time.Duration)

	// Business metrics
	RecordUserAction(action string, userID string)
	RecordAPICall(service, endpoint string, duration time.Duration, success bool)

	// System metrics
	RecordMemoryUsage(usage float64)
	RecordCPUUsage(usage float64)
	RecordGoroutines(count int)

	// Custom metrics
	RecordCustomMetric(name string, value float64, metricType string, labels map[string]string)

	// Health and lifecycle
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	GetHandler() gin.HandlerFunc
}

// MetricsManager manages metrics collection
type MetricsManager struct {
	provider Provider
	metrics  Metrics
	logger   logger.Logger
	config   *config.MetricsConfig
}

// NewMetricsManager creates a new metrics manager
func NewMetricsManager(cfg *config.MetricsConfig, log logger.Logger) *MetricsManager {
	var metrics Metrics

	switch Provider(cfg.Provider) {
	case PrometheusProvider:
		metrics = NewPrometheusMetrics(cfg)
	case DatadogProvider:
		metrics = NewDatadogMetrics(cfg)
	default:
		metrics = NewNoOpMetrics()
	}

	return &MetricsManager{
		provider: Provider(cfg.Provider),
		metrics:  metrics,
		logger:   log,
		config:   cfg,
	}
}

// Start starts the metrics collection
func (m *MetricsManager) Start(ctx context.Context) error {
	m.logger.WithContext(ctx).Infof("Starting metrics collection with provider: %s", string(m.provider))
	return m.metrics.Start(ctx)
}

// Stop stops the metrics collection
func (m *MetricsManager) Stop(ctx context.Context) error {
	m.logger.WithContext(ctx).Info("Stopping metrics collection")
	return m.metrics.Stop(ctx)
}

// GetMetrics returns the metrics instance
func (m *MetricsManager) GetMetrics() Metrics {
	return m.metrics
}

// GetHandler returns the Gin handler for metrics endpoint
func (m *MetricsManager) GetHandler() gin.HandlerFunc {
	return m.metrics.GetHandler()
}

// PrometheusMetrics implements Metrics interface using Prometheus
type PrometheusMetrics struct {
	registry *prometheus.Registry
	config   *config.MetricsConfig

	// HTTP metrics
	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
	httpRequestSize     *prometheus.HistogramVec
	httpResponseSize    *prometheus.HistogramVec

	// Database metrics
	dbQueryDuration     *prometheus.HistogramVec
	dbConnectionsActive *prometheus.GaugeVec
	dbConnectionsIdle   *prometheus.GaugeVec

	// Cache metrics
	cacheOperations        *prometheus.CounterVec
	cacheHits              *prometheus.CounterVec
	cacheMisses            *prometheus.CounterVec
	cacheOperationDuration *prometheus.HistogramVec

	// Business metrics
	userActions     *prometheus.CounterVec
	apiCalls        *prometheus.CounterVec
	apiCallDuration *prometheus.HistogramVec

	// System metrics
	memoryUsage prometheus.Gauge
	cpuUsage    prometheus.Gauge
	goroutines  prometheus.Gauge

	// Custom metrics
	customCounters   map[string]*prometheus.CounterVec
	customGauges     map[string]*prometheus.GaugeVec
	customHistograms map[string]*prometheus.HistogramVec
	customSummaries  map[string]*prometheus.SummaryVec
}

// NewPrometheusMetrics creates a new Prometheus metrics instance
func NewPrometheusMetrics(cfg *config.MetricsConfig) *PrometheusMetrics {
	registry := prometheus.NewRegistry()

	// HTTP metrics
	httpRequestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status_code"},
	)

	httpRequestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status_code"},
	)

	httpRequestSize := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "HTTP request size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "path"},
	)

	httpResponseSize := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "path"},
	)

	// Database metrics
	dbQueryDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation", "table", "success"},
	)

	dbConnectionsActive := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections_active",
			Help: "Number of active database connections",
		},
		[]string{"database"},
	)

	dbConnectionsIdle := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections_idle",
			Help: "Number of idle database connections",
		},
		[]string{"database"},
	)

	// Cache metrics
	cacheOperations := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_operations_total",
			Help: "Total number of cache operations",
		},
		[]string{"operation"},
	)

	cacheHits := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"operation"},
	)

	cacheMisses := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"operation"},
	)

	cacheOperationDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cache_operation_duration_seconds",
			Help:    "Cache operation duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)

	// Business metrics
	userActions := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "user_actions_total",
			Help: "Total number of user actions",
		},
		[]string{"action", "user_id"},
	)

	apiCalls := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_calls_total",
			Help: "Total number of API calls",
		},
		[]string{"service", "endpoint", "success"},
	)

	apiCallDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "api_call_duration_seconds",
			Help:    "API call duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "endpoint", "success"},
	)

	// System metrics
	memoryUsage := prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "memory_usage_bytes",
			Help: "Current memory usage in bytes",
		},
	)

	cpuUsage := prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "cpu_usage_percent",
			Help: "Current CPU usage percentage",
		},
	)

	goroutines := prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "goroutines_count",
			Help: "Current number of goroutines",
		},
	)

	// Register all metrics
	registry.MustRegister(
		httpRequestsTotal,
		httpRequestDuration,
		httpRequestSize,
		httpResponseSize,
		dbQueryDuration,
		dbConnectionsActive,
		dbConnectionsIdle,
		cacheOperations,
		cacheHits,
		cacheMisses,
		cacheOperationDuration,
		userActions,
		apiCalls,
		apiCallDuration,
		memoryUsage,
		cpuUsage,
		goroutines,
	)

	return &PrometheusMetrics{
		registry:               registry,
		config:                 cfg,
		httpRequestsTotal:      httpRequestsTotal,
		httpRequestDuration:    httpRequestDuration,
		httpRequestSize:        httpRequestSize,
		httpResponseSize:       httpResponseSize,
		dbQueryDuration:        dbQueryDuration,
		dbConnectionsActive:    dbConnectionsActive,
		dbConnectionsIdle:      dbConnectionsIdle,
		cacheOperations:        cacheOperations,
		cacheHits:              cacheHits,
		cacheMisses:            cacheMisses,
		cacheOperationDuration: cacheOperationDuration,
		userActions:            userActions,
		apiCalls:               apiCalls,
		apiCallDuration:        apiCallDuration,
		memoryUsage:            memoryUsage,
		cpuUsage:               cpuUsage,
		goroutines:             goroutines,
		customCounters:         make(map[string]*prometheus.CounterVec),
		customGauges:           make(map[string]*prometheus.GaugeVec),
		customHistograms:       make(map[string]*prometheus.HistogramVec),
		customSummaries:        make(map[string]*prometheus.SummaryVec),
	}
}

// IncrementCounter increments a counter metric
func (p *PrometheusMetrics) IncrementCounter(name string, labels map[string]string) {
	p.IncrementCounterBy(name, 1, labels)
}

// IncrementCounterBy increments a counter metric by a specific value
func (p *PrometheusMetrics) IncrementCounterBy(name string, value float64, labels map[string]string) {
	counter, exists := p.customCounters[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}
		counter = prometheus.NewCounterVec(
			prometheus.CounterOpts{Name: name, Help: fmt.Sprintf("Custom counter: %s", name)},
			labelNames,
		)
		p.registry.MustRegister(counter)
		p.customCounters[name] = counter
	}
	counter.With(labels).Add(value)
}

// SetGauge sets a gauge metric value
func (p *PrometheusMetrics) SetGauge(name string, value float64, labels map[string]string) {
	gauge, exists := p.customGauges[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}
		gauge = prometheus.NewGaugeVec(
			prometheus.GaugeOpts{Name: name, Help: fmt.Sprintf("Custom gauge: %s", name)},
			labelNames,
		)
		p.registry.MustRegister(gauge)
		p.customGauges[name] = gauge
	}
	gauge.With(labels).Set(value)
}

// IncrementGauge increments a gauge metric
func (p *PrometheusMetrics) IncrementGauge(name string, labels map[string]string) {
	gauge, exists := p.customGauges[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}
		gauge = prometheus.NewGaugeVec(
			prometheus.GaugeOpts{Name: name, Help: fmt.Sprintf("Custom gauge: %s", name)},
			labelNames,
		)
		p.registry.MustRegister(gauge)
		p.customGauges[name] = gauge
	}
	gauge.With(labels).Inc()
}

// DecrementGauge decrements a gauge metric
func (p *PrometheusMetrics) DecrementGauge(name string, labels map[string]string) {
	gauge, exists := p.customGauges[name]
	if exists {
		gauge.With(labels).Dec()
	}
}

// RecordHistogram records a histogram metric
func (p *PrometheusMetrics) RecordHistogram(name string, value float64, labels map[string]string) {
	histogram, exists := p.customHistograms[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}
		histogram = prometheus.NewHistogramVec(
			prometheus.HistogramOpts{Name: name, Help: fmt.Sprintf("Custom histogram: %s", name)},
			labelNames,
		)
		p.registry.MustRegister(histogram)
		p.customHistograms[name] = histogram
	}
	histogram.With(labels).Observe(value)
}

// RecordDuration records a duration metric
func (p *PrometheusMetrics) RecordDuration(name string, duration time.Duration, labels map[string]string) {
	p.RecordHistogram(name, duration.Seconds(), labels)
}

// RecordSummary records a summary metric
func (p *PrometheusMetrics) RecordSummary(name string, value float64, labels map[string]string) {
	summary, exists := p.customSummaries[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}
		summary = prometheus.NewSummaryVec(
			prometheus.SummaryOpts{Name: name, Help: fmt.Sprintf("Custom summary: %s", name)},
			labelNames,
		)
		p.registry.MustRegister(summary)
		p.customSummaries[name] = summary
	}
	summary.With(labels).Observe(value)
}

// RecordHTTPRequest records HTTP request metrics
func (p *PrometheusMetrics) RecordHTTPRequest(method, path string, statusCode int, duration time.Duration) {
	labels := prometheus.Labels{
		"method":      method,
		"path":        path,
		"status_code": strconv.Itoa(statusCode),
	}
	p.httpRequestsTotal.With(labels).Inc()
	p.httpRequestDuration.With(labels).Observe(duration.Seconds())
}

// RecordHTTPRequestSize records HTTP request size
func (p *PrometheusMetrics) RecordHTTPRequestSize(method, path string, size int64) {
	labels := prometheus.Labels{
		"method": method,
		"path":   path,
	}
	p.httpRequestSize.With(labels).Observe(float64(size))
}

// RecordHTTPResponseSize records HTTP response size
func (p *PrometheusMetrics) RecordHTTPResponseSize(method, path string, size int64) {
	labels := prometheus.Labels{
		"method": method,
		"path":   path,
	}
	p.httpResponseSize.With(labels).Observe(float64(size))
}

// RecordDatabaseQuery records database query metrics
func (p *PrometheusMetrics) RecordDatabaseQuery(operation, table string, duration time.Duration, success bool) {
	labels := prometheus.Labels{
		"operation": operation,
		"table":     table,
		"success":   strconv.FormatBool(success),
	}
	p.dbQueryDuration.With(labels).Observe(duration.Seconds())
}

// RecordDatabaseConnection records database connection metrics
func (p *PrometheusMetrics) RecordDatabaseConnection(database string, active, idle int) {
	labels := prometheus.Labels{"database": database}
	p.dbConnectionsActive.With(labels).Set(float64(active))
	p.dbConnectionsIdle.With(labels).Set(float64(idle))
}

// RecordCacheOperation records cache operation metrics
func (p *PrometheusMetrics) RecordCacheOperation(operation string, hit bool, duration time.Duration) {
	labels := prometheus.Labels{"operation": operation}
	p.cacheOperations.With(labels).Inc()
	p.cacheOperationDuration.With(labels).Observe(duration.Seconds())

	if hit {
		p.cacheHits.With(labels).Inc()
	} else {
		p.cacheMisses.With(labels).Inc()
	}
}

// RecordUserAction records user action metrics
func (p *PrometheusMetrics) RecordUserAction(action string, userID string) {
	labels := prometheus.Labels{
		"action":  action,
		"user_id": userID,
	}
	p.userActions.With(labels).Inc()
}

// RecordAPICall records API call metrics
func (p *PrometheusMetrics) RecordAPICall(service, endpoint string, duration time.Duration, success bool) {
	labels := prometheus.Labels{
		"service":  service,
		"endpoint": endpoint,
		"success":  strconv.FormatBool(success),
	}
	p.apiCalls.With(labels).Inc()
	p.apiCallDuration.With(labels).Observe(duration.Seconds())
}

// RecordMemoryUsage records memory usage
func (p *PrometheusMetrics) RecordMemoryUsage(usage float64) {
	p.memoryUsage.Set(usage)
}

// RecordCPUUsage records CPU usage
func (p *PrometheusMetrics) RecordCPUUsage(usage float64) {
	p.cpuUsage.Set(usage)
}

// RecordGoroutines records goroutine count
func (p *PrometheusMetrics) RecordGoroutines(count int) {
	p.goroutines.Set(float64(count))
}

// RecordCustomMetric records a custom metric
func (p *PrometheusMetrics) RecordCustomMetric(name string, value float64, metricType string, labels map[string]string) {
	switch metricType {
	case "counter":
		p.IncrementCounterBy(name, value, labels)
	case "gauge":
		p.SetGauge(name, value, labels)
	case "histogram":
		p.RecordHistogram(name, value, labels)
	case "summary":
		p.RecordSummary(name, value, labels)
	}
}

// Start starts the Prometheus metrics collection
func (p *PrometheusMetrics) Start(ctx context.Context) error {
	return nil
}

// Stop stops the Prometheus metrics collection
func (p *PrometheusMetrics) Stop(ctx context.Context) error {
	return nil
}

// GetHandler returns the Prometheus Gin handler
func (p *PrometheusMetrics) GetHandler() gin.HandlerFunc {
	handler := promhttp.HandlerFor(p.registry, promhttp.HandlerOpts{})
	return gin.WrapH(handler)
}

// DatadogMetrics implements Metrics interface using Datadog (placeholder)
type DatadogMetrics struct {
	config *config.MetricsConfig
}

// NewDatadogMetrics creates a new Datadog metrics instance
func NewDatadogMetrics(cfg *config.MetricsConfig) *DatadogMetrics {
	return &DatadogMetrics{config: cfg}
}

// Implement all Metrics interface methods for Datadog (placeholders)
func (d *DatadogMetrics) IncrementCounter(name string, labels map[string]string)                  {}
func (d *DatadogMetrics) IncrementCounterBy(name string, value float64, labels map[string]string) {}
func (d *DatadogMetrics) SetGauge(name string, value float64, labels map[string]string)           {}
func (d *DatadogMetrics) IncrementGauge(name string, labels map[string]string)                    {}
func (d *DatadogMetrics) DecrementGauge(name string, labels map[string]string)                    {}
func (d *DatadogMetrics) RecordHistogram(name string, value float64, labels map[string]string)    {}
func (d *DatadogMetrics) RecordDuration(name string, duration time.Duration, labels map[string]string) {
}
func (d *DatadogMetrics) RecordSummary(name string, value float64, labels map[string]string) {}
func (d *DatadogMetrics) RecordHTTPRequest(method, path string, statusCode int, duration time.Duration) {
}
func (d *DatadogMetrics) RecordHTTPRequestSize(method, path string, size int64)  {}
func (d *DatadogMetrics) RecordHTTPResponseSize(method, path string, size int64) {}
func (d *DatadogMetrics) RecordDatabaseQuery(operation, table string, duration time.Duration, success bool) {
}
func (d *DatadogMetrics) RecordDatabaseConnection(database string, active, idle int)              {}
func (d *DatadogMetrics) RecordCacheOperation(operation string, hit bool, duration time.Duration) {}
func (d *DatadogMetrics) RecordUserAction(action string, userID string)                           {}
func (d *DatadogMetrics) RecordAPICall(service, endpoint string, duration time.Duration, success bool) {
}
func (d *DatadogMetrics) RecordMemoryUsage(usage float64) {}
func (d *DatadogMetrics) RecordCPUUsage(usage float64)    {}
func (d *DatadogMetrics) RecordGoroutines(count int)      {}
func (d *DatadogMetrics) RecordCustomMetric(name string, value float64, metricType string, labels map[string]string) {
}
func (d *DatadogMetrics) Start(ctx context.Context) error { return nil }
func (d *DatadogMetrics) Stop(ctx context.Context) error  { return nil }
func (d *DatadogMetrics) GetHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(404, gin.H{"error": "Datadog metrics endpoint not implemented"})
	}
}

// NoOpMetrics implements Metrics interface with no-op operations
type NoOpMetrics struct{}

// NewNoOpMetrics creates a new no-op metrics instance
func NewNoOpMetrics() *NoOpMetrics {
	return &NoOpMetrics{}
}

// Implement all Metrics interface methods as no-ops
func (n *NoOpMetrics) IncrementCounter(name string, labels map[string]string)                       {}
func (n *NoOpMetrics) IncrementCounterBy(name string, value float64, labels map[string]string)      {}
func (n *NoOpMetrics) SetGauge(name string, value float64, labels map[string]string)                {}
func (n *NoOpMetrics) IncrementGauge(name string, labels map[string]string)                         {}
func (n *NoOpMetrics) DecrementGauge(name string, labels map[string]string)                         {}
func (n *NoOpMetrics) RecordHistogram(name string, value float64, labels map[string]string)         {}
func (n *NoOpMetrics) RecordDuration(name string, duration time.Duration, labels map[string]string) {}
func (n *NoOpMetrics) RecordSummary(name string, value float64, labels map[string]string)           {}
func (n *NoOpMetrics) RecordHTTPRequest(method, path string, statusCode int, duration time.Duration) {
}
func (n *NoOpMetrics) RecordHTTPRequestSize(method, path string, size int64)  {}
func (n *NoOpMetrics) RecordHTTPResponseSize(method, path string, size int64) {}
func (n *NoOpMetrics) RecordDatabaseQuery(operation, table string, duration time.Duration, success bool) {
}
func (n *NoOpMetrics) RecordDatabaseConnection(database string, active, idle int)                   {}
func (n *NoOpMetrics) RecordCacheOperation(operation string, hit bool, duration time.Duration)      {}
func (n *NoOpMetrics) RecordUserAction(action string, userID string)                                {}
func (n *NoOpMetrics) RecordAPICall(service, endpoint string, duration time.Duration, success bool) {}
func (n *NoOpMetrics) RecordMemoryUsage(usage float64)                                              {}
func (n *NoOpMetrics) RecordCPUUsage(usage float64)                                                 {}
func (n *NoOpMetrics) RecordGoroutines(count int)                                                   {}
func (n *NoOpMetrics) RecordCustomMetric(name string, value float64, metricType string, labels map[string]string) {
}
func (n *NoOpMetrics) Start(ctx context.Context) error { return nil }
func (n *NoOpMetrics) Stop(ctx context.Context) error  { return nil }
func (n *NoOpMetrics) GetHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(404, gin.H{"error": "Metrics not enabled"})
	}
}

// Helper functions for common metric operations

// Timer helps measure execution time
type Timer struct {
	start   time.Time
	name    string
	labels  map[string]string
	metrics Metrics
}

// NewTimer creates a new timer
func NewTimer(metrics Metrics, name string, labels map[string]string) *Timer {
	return &Timer{
		start:   time.Now(),
		name:    name,
		labels:  labels,
		metrics: metrics,
	}
}

// Stop stops the timer and records the duration
func (t *Timer) Stop() {
	duration := time.Since(t.start)
	t.metrics.RecordDuration(t.name, duration, t.labels)
}

// MetricsMiddleware for Gin HTTP metrics
func MetricsMiddleware(metrics Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Record metrics
		duration := time.Since(start)
		statusCode := c.Writer.Status()

		metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, statusCode, duration)

		if c.Request.ContentLength > 0 {
			metrics.RecordHTTPRequestSize(c.Request.Method, c.Request.URL.Path, c.Request.ContentLength)
		}

		// Record response size if available
		if size := c.Writer.Size(); size > 0 {
			metrics.RecordHTTPResponseSize(c.Request.Method, c.Request.URL.Path, int64(size))
		}
	}
}
