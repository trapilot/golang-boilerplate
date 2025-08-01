package tracing

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go-web-app/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/jaeger"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// Provider represents different tracing providers
type Provider string

const (
	JaegerProvider Provider = "jaeger"
	ZipkinProvider Provider = "zipkin"
	NoOpProvider   Provider = "noop"
)

// Config represents database configuration
type Config struct {
	Provider       string        `yaml:"provider" json:"provider"`
	Enabled        bool          `yaml:"enabled" json:"enabled"`
	Endpoint       string        `yaml:"endpoint" json:"endpoint"`
	ServiceName    string        `yaml:"service_name" env:"service_name"`
	ServiceVersion string        `yaml:"service_version" env:"service_version"`
	Environment    string        `yaml:"environment" env:"environment"`
	SampleRate     float64       `yaml:"sample_rate" json:"sample_rate"`
	ConnectTimeout time.Duration `yaml:"connect_timeout" json:"connect_timeout"`
}

// Tracer interface defines the contract for distributed tracing
type Tracer interface {
	// Span operations
	StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (context.Context, Span)
	StartSpanFromContext(ctx context.Context, operationName string, opts ...SpanOption) (context.Context, Span)

	// Context operations
	SpanFromContext(ctx context.Context) Span
	ContextWithSpan(ctx context.Context, span Span) context.Context

	// Propagation
	Inject(ctx context.Context, carrier interface{}) error
	Extract(ctx context.Context, carrier interface{}) (context.Context, error)

	// Lifecycle
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Flush(ctx context.Context) error
}

// Span interface defines span operations
type Span interface {
	// Span lifecycle
	End()
	Finish()

	// Span data
	SetName(name string)
	SetTag(key string, value interface{})
	SetAttribute(key string, value interface{})
	SetAttributes(attributes ...attribute.KeyValue)
	SetStatus(code SpanStatusCode, description string)

	// Events
	AddEvent(name string, attributes ...attribute.KeyValue)
	RecordError(err error, attributes ...attribute.KeyValue)

	// Context
	SpanContext() SpanContext
	IsRecording() bool

	// Baggage (for cross-process context)
	SetBaggageItem(key, value string)
	GetBaggageItem(key string) string
}

// SpanContext represents span context information
type SpanContext interface {
	TraceID() string
	SpanID() string
	IsSampled() bool
	IsValid() bool
}

// SpanStatusCode represents span status
type SpanStatusCode int

const (
	StatusCodeUnset SpanStatusCode = iota
	StatusCodeOK
	StatusCodeError
)

// SpanOption configures span creation
type SpanOption interface {
	apply(*spanConfig)
}

type spanConfig struct {
	attributes []attribute.KeyValue
	spanKind   oteltrace.SpanKind
	parent     oteltrace.SpanContext
}

type spanOptionFunc func(*spanConfig)

func (f spanOptionFunc) apply(c *spanConfig) {
	f(c)
}

// WithAttributes adds attributes to a span
func WithAttributes(attrs ...attribute.KeyValue) SpanOption {
	return spanOptionFunc(func(c *spanConfig) {
		c.attributes = append(c.attributes, attrs...)
	})
}

// WithSpanKind sets the span kind
func WithSpanKind(kind SpanKind) SpanOption {
	return spanOptionFunc(func(c *spanConfig) {
		c.spanKind = oteltrace.SpanKind(kind)
	})
}

// SpanKind represents the kind of span
type SpanKind int

const (
	SpanKindInternal SpanKind = iota
	SpanKindServer
	SpanKindClient
	SpanKindProducer
	SpanKindConsumer
)

// TracingManager manages distributed tracing
type TracingManager struct {
	provider Provider
	config   *Config
	tracer   Tracer
	logger   logger.Logger
}

// NewTracingManager creates a new tracing manager
func NewTracingManager(cfg *Config, log logger.Logger) (*TracingManager, error) {
	var tracer Tracer
	var err error

	switch Provider(cfg.Provider) {
	case JaegerProvider:
		tracer, err = NewJaegerTracer(cfg)
	case ZipkinProvider:
		tracer, err = NewZipkinTracer(cfg)
	default:
		tracer = NewNoOpTracer()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create tracer: %w", err)
	}

	return &TracingManager{
		provider: Provider(cfg.Provider),
		tracer:   tracer,
		logger:   log,
		config:   cfg,
	}, nil
}

// Start starts the tracing system
func (t *TracingManager) Start(ctx context.Context) error {
	t.logger.WithContext(ctx).Info(fmt.Sprintf("Starting tracing with provider: %s", string(t.provider)))
	return t.tracer.Start(ctx)
}

// Stop stops the tracing system
func (t *TracingManager) Stop(ctx context.Context) error {
	t.logger.WithContext(ctx).Info("Stopping tracing")
	return t.tracer.Stop(ctx)
}

// GetTracer returns the tracer instance
func (t *TracingManager) GetTracer() Tracer {
	return t.tracer
}

// OpenTelemetryTracer implements Tracer interface using OpenTelemetry
type OpenTelemetryTracer struct {
	tracer   oteltrace.Tracer
	provider *trace.TracerProvider
	config   *Config
}

// NewJaegerTracer creates a new Jaeger tracer
func NewJaegerTracer(cfg *Config) (*OpenTelemetryTracer, error) {
	// Create Jaeger exporter
	exporter, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(cfg.Endpoint)))
	if err != nil {
		return nil, fmt.Errorf("failed to create Jaeger exporter: %w", err)
	}

	// Create resource
	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create tracer provider
	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
		trace.WithSampler(trace.TraceIDRatioBased(cfg.SampleRate)),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	tracer := tp.Tracer(cfg.ServiceName)

	return &OpenTelemetryTracer{
		tracer:   tracer,
		provider: tp,
		config:   cfg,
	}, nil
}

// NewZipkinTracer creates a new Zipkin tracer
func NewZipkinTracer(cfg *Config) (*OpenTelemetryTracer, error) {
	// Create Zipkin exporter
	exporter, err := zipkin.New(cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create Zipkin exporter: %w", err)
	}

	// Create resource
	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create tracer provider
	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
		trace.WithSampler(trace.TraceIDRatioBased(cfg.SampleRate)),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	tracer := tp.Tracer(cfg.ServiceName)

	return &OpenTelemetryTracer{
		tracer:   tracer,
		provider: tp,
		config:   cfg,
	}, nil
}

// StartSpan starts a new span
func (o *OpenTelemetryTracer) StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (context.Context, Span) {
	config := &spanConfig{}
	for _, opt := range opts {
		opt.apply(config)
	}

	spanOpts := []oteltrace.SpanStartOption{
		oteltrace.WithAttributes(config.attributes...),
		oteltrace.WithSpanKind(config.spanKind),
	}

	ctx, span := o.tracer.Start(ctx, operationName, spanOpts...)
	return ctx, &OpenTelemetrySpan{span: span}
}

// StartSpanFromContext starts a new span from context
func (o *OpenTelemetryTracer) StartSpanFromContext(ctx context.Context, operationName string, opts ...SpanOption) (context.Context, Span) {
	return o.StartSpan(ctx, operationName, opts...)
}

// SpanFromContext extracts span from context
func (o *OpenTelemetryTracer) SpanFromContext(ctx context.Context) Span {
	span := oteltrace.SpanFromContext(ctx)
	return &OpenTelemetrySpan{span: span}
}

// ContextWithSpan adds span to context
func (o *OpenTelemetryTracer) ContextWithSpan(ctx context.Context, span Span) context.Context {
	if otelSpan, ok := span.(*OpenTelemetrySpan); ok {
		return oteltrace.ContextWithSpan(ctx, otelSpan.span)
	}
	return ctx
}

// Inject injects span context into carrier
func (o *OpenTelemetryTracer) Inject(ctx context.Context, carrier interface{}) error {
	if headers, ok := carrier.(http.Header); ok {
		otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(headers))
		return nil
	}
	return fmt.Errorf("unsupported carrier type")
}

// Extract extracts span context from carrier
func (o *OpenTelemetryTracer) Extract(ctx context.Context, carrier interface{}) (context.Context, error) {
	if headers, ok := carrier.(http.Header); ok {
		return otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(headers)), nil
	}
	return ctx, fmt.Errorf("unsupported carrier type")
}

// Start starts the tracer
func (o *OpenTelemetryTracer) Start(ctx context.Context) error {
	return nil
}

// Stop stops the tracer
func (o *OpenTelemetryTracer) Stop(ctx context.Context) error {
	return o.provider.Shutdown(ctx)
}

// Flush flushes pending spans
func (o *OpenTelemetryTracer) Flush(ctx context.Context) error {
	return o.provider.ForceFlush(ctx)
}

// OpenTelemetrySpan implements Span interface using OpenTelemetry
type OpenTelemetrySpan struct {
	span oteltrace.Span
}

// End ends the span
func (o *OpenTelemetrySpan) End() {
	o.span.End()
}

// Finish finishes the span (alias for End)
func (o *OpenTelemetrySpan) Finish() {
	o.End()
}

// SetName sets the span name
func (o *OpenTelemetrySpan) SetName(name string) {
	o.span.SetName(name)
}

// SetTag sets a tag (alias for SetAttribute)
func (o *OpenTelemetrySpan) SetTag(key string, value interface{}) {
	o.SetAttribute(key, value)
}

// SetAttribute sets an attribute
func (o *OpenTelemetrySpan) SetAttribute(key string, value interface{}) {
	switch v := value.(type) {
	case string:
		o.span.SetAttributes(attribute.String(key, v))
	case int:
		o.span.SetAttributes(attribute.Int(key, v))
	case int64:
		o.span.SetAttributes(attribute.Int64(key, v))
	case float64:
		o.span.SetAttributes(attribute.Float64(key, v))
	case bool:
		o.span.SetAttributes(attribute.Bool(key, v))
	default:
		o.span.SetAttributes(attribute.String(key, fmt.Sprintf("%v", v)))
	}
}

// SetAttributes sets multiple attributes
func (o *OpenTelemetrySpan) SetAttributes(attributes ...attribute.KeyValue) {
	o.span.SetAttributes(attributes...)
}

// SetStatus sets the span status
func (o *OpenTelemetrySpan) SetStatus(code SpanStatusCode, description string) {
	var otelCode codes.Code
	switch code {
	case StatusCodeOK:
		otelCode = codes.Ok
	case StatusCodeError:
		otelCode = codes.Error
	default:
		otelCode = codes.Unset
	}
	o.span.SetStatus(otelCode, description)
}

// AddEvent adds an event to the span
func (o *OpenTelemetrySpan) AddEvent(name string, attributes ...attribute.KeyValue) {
	o.span.AddEvent(name, oteltrace.WithAttributes(attributes...))
}

// RecordError records an error
func (o *OpenTelemetrySpan) RecordError(err error, attributes ...attribute.KeyValue) {
	o.span.RecordError(err, oteltrace.WithAttributes(attributes...))
	o.SetStatus(StatusCodeError, err.Error())
}

// SpanContext returns the span context
func (o *OpenTelemetrySpan) SpanContext() SpanContext {
	return &OpenTelemetrySpanContext{spanContext: o.span.SpanContext()}
}

// IsRecording returns whether the span is recording
func (o *OpenTelemetrySpan) IsRecording() bool {
	return o.span.IsRecording()
}

// SetBaggageItem sets a baggage item (placeholder)
func (o *OpenTelemetrySpan) SetBaggageItem(key, value string) {
	// OpenTelemetry uses Baggage API differently
	// This is a placeholder for compatibility
}

// GetBaggageItem gets a baggage item (placeholder)
func (o *OpenTelemetrySpan) GetBaggageItem(key string) string {
	// OpenTelemetry uses Baggage API differently
	// This is a placeholder for compatibility
	return ""
}

// OpenTelemetrySpanContext implements SpanContext interface
type OpenTelemetrySpanContext struct {
	spanContext oteltrace.SpanContext
}

// TraceID returns the trace ID
func (o *OpenTelemetrySpanContext) TraceID() string {
	return o.spanContext.TraceID().String()
}

// SpanID returns the span ID
func (o *OpenTelemetrySpanContext) SpanID() string {
	return o.spanContext.SpanID().String()
}

// IsSampled returns whether the span is sampled
func (o *OpenTelemetrySpanContext) IsSampled() bool {
	return o.spanContext.IsSampled()
}

// IsValid returns whether the span context is valid
func (o *OpenTelemetrySpanContext) IsValid() bool {
	return o.spanContext.IsValid()
}

// NoOpTracer implements Tracer interface with no-op operations
type NoOpTracer struct{}

// NewNoOpTracer creates a new no-op tracer
func NewNoOpTracer() *NoOpTracer {
	return &NoOpTracer{}
}

// Implement all Tracer interface methods as no-ops
func (n *NoOpTracer) StartSpan(ctx context.Context, operationName string, opts ...SpanOption) (context.Context, Span) {
	return ctx, &NoOpSpan{}
}

func (n *NoOpTracer) StartSpanFromContext(ctx context.Context, operationName string, opts ...SpanOption) (context.Context, Span) {
	return ctx, &NoOpSpan{}
}

func (n *NoOpTracer) SpanFromContext(ctx context.Context) Span {
	return &NoOpSpan{}
}

func (n *NoOpTracer) ContextWithSpan(ctx context.Context, span Span) context.Context {
	return ctx
}

func (n *NoOpTracer) Inject(ctx context.Context, carrier interface{}) error {
	return nil
}

func (n *NoOpTracer) Extract(ctx context.Context, carrier interface{}) (context.Context, error) {
	return ctx, nil
}

func (n *NoOpTracer) Start(ctx context.Context) error {
	return nil
}

func (n *NoOpTracer) Stop(ctx context.Context) error {
	return nil
}

func (n *NoOpTracer) Flush(ctx context.Context) error {
	return nil
}

// NoOpSpan implements Span interface with no-op operations
type NoOpSpan struct{}

func (n *NoOpSpan) End()                                                    {}
func (n *NoOpSpan) Finish()                                                 {}
func (n *NoOpSpan) SetName(name string)                                     {}
func (n *NoOpSpan) SetTag(key string, value interface{})                    {}
func (n *NoOpSpan) SetAttribute(key string, value interface{})              {}
func (n *NoOpSpan) SetAttributes(attributes ...attribute.KeyValue)          {}
func (n *NoOpSpan) SetStatus(code SpanStatusCode, description string)       {}
func (n *NoOpSpan) AddEvent(name string, attributes ...attribute.KeyValue)  {}
func (n *NoOpSpan) RecordError(err error, attributes ...attribute.KeyValue) {}
func (n *NoOpSpan) SpanContext() SpanContext                                { return &NoOpSpanContext{} }
func (n *NoOpSpan) IsRecording() bool                                       { return false }
func (n *NoOpSpan) SetBaggageItem(key, value string)                        {}
func (n *NoOpSpan) GetBaggageItem(key string) string                        { return "" }

// NoOpSpanContext implements SpanContext interface with no-op operations
type NoOpSpanContext struct{}

func (n *NoOpSpanContext) TraceID() string { return "" }
func (n *NoOpSpanContext) SpanID() string  { return "" }
func (n *NoOpSpanContext) IsSampled() bool { return false }
func (n *NoOpSpanContext) IsValid() bool   { return false }

// Helper functions and middleware

// GinTracingMiddleware creates Gin tracing middleware
func GinTracingMiddleware(tracer Tracer) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract span context from headers
		ctx, _ := tracer.Extract(c.Request.Context(), c.Request.Header)

		// Start new span
		ctx, span := tracer.StartSpan(ctx, fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path),
			WithSpanKind(SpanKindServer),
			WithAttributes(
				attribute.String("http.method", c.Request.Method),
				attribute.String("http.url", c.Request.URL.String()),
				attribute.String("http.scheme", c.Request.URL.Scheme),
				attribute.String("http.host", c.Request.Host),
				attribute.String("http.user_agent", c.Request.UserAgent()),
				attribute.String("http.route", c.FullPath()),
			),
		)
		defer span.End()

		// Add span to request context
		c.Request = c.Request.WithContext(ctx)

		// Process request
		c.Next()

		// Set response attributes
		statusCode := c.Writer.Status()
		span.SetAttribute("http.status_code", statusCode)
		if statusCode >= 400 {
			span.SetStatus(StatusCodeError, fmt.Sprintf("HTTP %d", statusCode))
		} else {
			span.SetStatus(StatusCodeOK, "")
		}
	}
}

// HTTPTracingMiddleware creates HTTP tracing middleware (deprecated, use GinTracingMiddleware)
func HTTPTracingMiddleware(tracer Tracer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract span context from headers
			ctx, _ := tracer.Extract(r.Context(), r.Header)

			// Start new span
			ctx, span := tracer.StartSpan(ctx, fmt.Sprintf("%s %s", r.Method, r.URL.Path),
				WithSpanKind(SpanKindServer),
				WithAttributes(
					attribute.String("http.method", r.Method),
					attribute.String("http.url", r.URL.String()),
					attribute.String("http.scheme", r.URL.Scheme),
					attribute.String("http.host", r.Host),
					attribute.String("http.user_agent", r.UserAgent()),
				),
			)
			defer span.End()

			// Add span to request context
			r = r.WithContext(ctx)

			// Wrap response writer to capture status code
			wrapped := &tracingResponseWriter{ResponseWriter: w, statusCode: 200}

			next.ServeHTTP(wrapped, r)

			// Set response attributes
			span.SetAttribute("http.status_code", wrapped.statusCode)
			if wrapped.statusCode >= 400 {
				span.SetStatus(StatusCodeError, fmt.Sprintf("HTTP %d", wrapped.statusCode))
			} else {
				span.SetStatus(StatusCodeOK, "")
			}
		})
	}
}

type tracingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *tracingResponseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// DatabaseTracingWrapper wraps database operations with tracing
func DatabaseTracingWrapper(tracer Tracer, operation, table string) func(ctx context.Context, fn func(context.Context) error) error {
	return func(ctx context.Context, fn func(context.Context) error) error {
		ctx, span := tracer.StartSpan(ctx, fmt.Sprintf("db.%s", operation),
			WithSpanKind(SpanKindClient),
			WithAttributes(
				attribute.String("db.operation", operation),
				attribute.String("db.table", table),
			),
		)
		defer span.End()

		err := fn(ctx)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(StatusCodeError, err.Error())
		} else {
			span.SetStatus(StatusCodeOK, "")
		}

		return err
	}
}

// CacheTracingWrapper wraps cache operations with tracing
func CacheTracingWrapper(tracer Tracer, operation string) func(ctx context.Context, fn func(context.Context) error) error {
	return func(ctx context.Context, fn func(context.Context) error) error {
		ctx, span := tracer.StartSpan(ctx, fmt.Sprintf("cache.%s", operation),
			WithSpanKind(SpanKindClient),
			WithAttributes(
				attribute.String("cache.operation", operation),
			),
		)
		defer span.End()

		err := fn(ctx)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(StatusCodeError, err.Error())
		} else {
			span.SetStatus(StatusCodeOK, "")
		}

		return err
	}
}

// EventTracingWrapper wraps event operations with tracing
func EventTracingWrapper(tracer Tracer, operation, topic string) func(ctx context.Context, fn func(context.Context) error) error {
	return func(ctx context.Context, fn func(context.Context) error) error {
		ctx, span := tracer.StartSpan(ctx, fmt.Sprintf("event.%s", operation),
			WithSpanKind(SpanKindProducer),
			WithAttributes(
				attribute.String("event.operation", operation),
				attribute.String("event.topic", topic),
			),
		)
		defer span.End()

		err := fn(ctx)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(StatusCodeError, err.Error())
		} else {
			span.SetStatus(StatusCodeOK, "")
		}

		return err
	}
}
