package telemetry

import (
	"context"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	// "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	initialized    bool
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
	tracer         trace.Tracer
	meter          metric.Meter
	shutdown       func(context.Context) error
)

const (
	ServiceName    = "imposition-cli"
	ServiceVersion = "0.1.0"
)

// InitTelemetry sets up OpenTelemetry with auto-detection
func InitTelemetry() {
	if initialized {
		return
	}

	logger := Logger.WithField("component", "telemetry")

	// Check if collector is available
	if isCollectorAvailable() {
		logger.Info("OpenTelemetry: Collector detected at localhost:4318, enabling tracing and metrics")
		initOTLP()
	} else {
		logger.Debug("OpenTelemetry: No collector detected, using noop providers")
		initNoop()
	}

	initialized = true
}

// initOTLP initializes full OTLP exporters when collector is available
func initOTLP() {
	ctx := context.Background()
	logger := Logger.WithField("component", "otlp")

	// Create resource with service information
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(ServiceName),
			semconv.ServiceVersionKey.String(ServiceVersion),
		),
	)
	if err != nil {
		logger.WithError(err).Error("Failed to create resource")
		initNoop()
		return
	}

	// Initialize trace exporter
	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint("localhost:4318"),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		logger.WithError(err).Error("Failed to create trace exporter")
		initNoop()
		return
	}

	// Initialize tracer provider
	tracerProvider = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	// Create metric provider with OTLP exporter (temporarily disabled due to URL issue)
	// metricExporter, err := otlpmetrichttp.New(ctx,
	// 	otlpmetrichttp.WithEndpoint("http://localhost:4318"),
	// 	otlpmetrichttp.WithInsecure(),
	// )
	// if err != nil {
	// 	logger.WithError(err).Error("Failed to create metric exporter")
	// 	initNoop()
	// 	return
	// }

	meterProvider = sdkmetric.NewMeterProvider(
		// sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter)),
		sdkmetric.WithResource(res),
	)

	// Set global providers
	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Initialize tracer and meter instances
	tracer = otel.Tracer(ServiceName)
	meter = otel.Meter(ServiceName)

	// Set shutdown function
	shutdown = func(ctx context.Context) error {
		if err := tracerProvider.Shutdown(ctx); err != nil {
			return err
		}
		if err := meterProvider.Shutdown(ctx); err != nil {
			return err
		}
		return nil
	}

	logger.Info("OpenTelemetry initialized with OTLP exporters")
}

// initNoop initializes noop providers for when no collector is available
func initNoop() {
	logger := Logger.WithField("component", "noop")

	// Use noop providers
	otel.SetTracerProvider(trace.NewNoopTracerProvider())
	otel.SetMeterProvider(sdkmetric.NewMeterProvider())

	tracer = otel.Tracer(ServiceName)
	meter = otel.Meter(ServiceName)

	shutdown = func(context.Context) error { return nil }

	logger.Debug("OpenTelemetry initialized with noop providers")
}

// isCollectorAvailable checks if an OTLP collector is running on localhost:4318
func isCollectorAvailable() bool {
	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	resp, err := client.Get("http://localhost:4318/v1/traces")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// Collector should return 405 Method Not Allowed for GET on traces endpoint
	// or any response code indicating the endpoint exists
	return resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode < 500
}

// Shutdown gracefully shuts down telemetry providers
func Shutdown(ctx context.Context) error {
	if shutdown != nil {
		return shutdown(ctx)
	}
	return nil
}

// StartOperation creates a new span for an operation
func StartOperation(ctx context.Context, operationName string) (context.Context, trace.Span) {
	newCtx, span := tracer.Start(ctx, operationName)
	Logger.WithField("span_id", span.SpanContext().SpanID().String()).
		WithField("operation", operationName).
		Debug("Started span")
	return newCtx, span
}

// FinishOperation ends a span
func FinishOperation(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		Logger.WithField("span_id", span.SpanContext().SpanID().String()).
			WithError(err).Debug("Finished span with error")
	} else {
		Logger.WithField("span_id", span.SpanContext().SpanID().String()).
			Debug("Finished span successfully")
	}
	span.End()
}

// RecordMetric records a metric value
func RecordMetric(ctx context.Context, name string, value float64, attributes map[string]string) {
	// This is a simplified implementation - you might want to cache instruments
	counter, err := meter.Float64Counter(name)
	if err != nil {
		Logger.WithError(err).WithField("metric", name).Error("Failed to create counter")
		return
	}

	// Convert string map to attribute options
	attrs := make([]attribute.KeyValue, 0, len(attributes))
	for k, v := range attributes {
		attrs = append(attrs, attribute.String(k, v))
	}

	counter.Add(ctx, value, metric.WithAttributes(attrs...))
}
