package observability

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

// OTELConfig contains OpenTelemetry configuration
type OTELConfig struct {
	Endpoint    string
	ServiceName string
	Environment string
}

// OTELManager manages OpenTelemetry setup and metrics
type OTELManager struct {
	tracer         trace.Tracer
	meter          metric.Meter
	tracerProvider *sdktrace.TracerProvider

	// Metrics
	requestsTotal   metric.Int64Counter
	latencyMs       metric.Float64Histogram
	verifySuccess   metric.Int64Counter
	verifyFailure   metric.Int64Counter
	algoVersionInfo metric.Int64UpDownCounter
}

// NewOTELManager creates a new OpenTelemetry manager
func NewOTELManager(config OTELConfig) (*OTELManager, error) {
	if config.Endpoint == "" {
		// Return a no-op manager if no endpoint is configured
		return &OTELManager{}, nil
	}

	// Create resource
	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(config.ServiceName),
			semconv.DeploymentEnvironmentKey.String(config.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTEL resource: %w", err)
	}

	// Create OTLP HTTP exporter
	exporter, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithEndpoint(config.Endpoint),
		otlptracehttp.WithInsecure(), // Configure TLS as needed
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	// Create tracer provider
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tracerProvider)

	// Set global propagator
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Create tracer and meter
	tracer := otel.Tracer("clankertrap")
	meter := otel.Meter("clankertrap")

	// Initialize metrics
	manager := &OTELManager{
		tracer:         tracer,
		meter:          meter,
		tracerProvider: tracerProvider,
	}

	if err := manager.initializeMetrics(); err != nil {
		return nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}

	return manager, nil
}

// initializeMetrics sets up all the metrics instruments
func (m *OTELManager) initializeMetrics() error {
	var err error

	// Requests total counter
	m.requestsTotal, err = m.meter.Int64Counter(
		"wm_requests_total",
		metric.WithDescription("Total number of watermark requests"),
	)
	if err != nil {
		return fmt.Errorf("failed to create requests_total counter: %w", err)
	}

	// Latency histogram
	m.latencyMs, err = m.meter.Float64Histogram(
		"wm_latency_ms",
		metric.WithDescription("Request latency in milliseconds"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return fmt.Errorf("failed to create latency histogram: %w", err)
	}

	// Verify success counter
	m.verifySuccess, err = m.meter.Int64Counter(
		"wm_verify_success_total",
		metric.WithDescription("Total number of successful verifications"),
	)
	if err != nil {
		return fmt.Errorf("failed to create verify_success counter: %w", err)
	}

	// Verify failure counter
	m.verifyFailure, err = m.meter.Int64Counter(
		"wm_verify_failure_total",
		metric.WithDescription("Total number of failed verifications"),
	)
	if err != nil {
		return fmt.Errorf("failed to create verify_failure counter: %w", err)
	}

	// Algorithm version info gauge
	m.algoVersionInfo, err = m.meter.Int64UpDownCounter(
		"wm_algo_version_info",
		metric.WithDescription("Algorithm version information"),
	)
	if err != nil {
		return fmt.Errorf("failed to create algo_version_info gauge: %w", err)
	}

	return nil
}

// StartSpan starts a new tracing span
func (m *OTELManager) StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	if m.tracer == nil {
		return ctx, trace.SpanFromContext(ctx)
	}
	return m.tracer.Start(ctx, name, opts...)
}

// RecordRequest records a request metric
func (m *OTELManager) RecordRequest(ctx context.Context, operation, scheme, code string) {
	if m.requestsTotal == nil {
		return
	}

	m.requestsTotal.Add(ctx, 1, metric.WithAttributes(
		attribute.String("op", operation),
		attribute.String("scheme", scheme),
		attribute.String("code", code),
	))
}

// RecordLatency records a latency metric
func (m *OTELManager) RecordLatency(ctx context.Context, operation string, duration time.Duration) {
	if m.latencyMs == nil {
		return
	}

	m.latencyMs.Record(ctx, float64(duration.Milliseconds()), metric.WithAttributes(
		attribute.String("op", operation),
	))
}

// RecordVerifySuccess records a successful verification
func (m *OTELManager) RecordVerifySuccess(ctx context.Context) {
	if m.verifySuccess == nil {
		return
	}

	m.verifySuccess.Add(ctx, 1)
}

// RecordVerifyFailure records a failed verification
func (m *OTELManager) RecordVerifyFailure(ctx context.Context, reason string) {
	if m.verifyFailure == nil {
		return
	}

	m.verifyFailure.Add(ctx, 1, metric.WithAttributes(
		attribute.String("reason", reason),
	))
}

// SetAlgoVersion sets the algorithm version gauge
func (m *OTELManager) SetAlgoVersion(ctx context.Context, version string) {
	if m.algoVersionInfo == nil {
		return
	}

	m.algoVersionInfo.Add(ctx, 1, metric.WithAttributes(
		attribute.String("version", version),
	))
}

// Shutdown gracefully shuts down the OTEL manager
func (m *OTELManager) Shutdown(ctx context.Context) error {
	if m.tracerProvider == nil {
		return nil
	}

	return m.tracerProvider.Shutdown(ctx)
}

// IsEnabled returns true if OpenTelemetry is configured
func (m *OTELManager) IsEnabled() bool {
	return m.tracer != nil
}
