package telemetry

import (
	"context"
	"net/http"
	"time"
)

var (
	initialized bool
)

// InitTelemetry sets up simple telemetry
// This is a placeholder for now - we'll implement full OpenTelemetry later
func InitTelemetry() {
	if initialized {
		return
	}

	logger := Logger

	// Check if collector is available
	if isCollectorAvailable() {
		logger.Debug("OpenTelemetry: Collector detected at localhost:4318")
		// TODO: Initialize OTLP exporter when we implement Phase 4
	} else {
		logger.Debug("OpenTelemetry: No collector detected, telemetry disabled")
	}

	initialized = true
}

// Shutdown cleanly shuts down telemetry
func Shutdown(ctx context.Context) error {
	// TODO: Implement proper shutdown in Phase 4
	return nil
}

// isCollectorAvailable checks if an OTLP collector is available at localhost:4318
func isCollectorAvailable() bool {
	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	// Try a simple HTTP request to the OTLP endpoint
	resp, err := client.Get("http://localhost:4318/v1/traces")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// Any response (even 404) means the collector is running
	return true
}

// StartOperation logs the start of an operation
// This is a simple implementation - will be replaced with proper tracing in Phase 4
func StartOperation(name string) func() {
	logger := Logger
	start := time.Now()

	logger.WithField("operation", name).Debug("Operation started")

	return func() {
		duration := time.Since(start)
		logger.WithFields(map[string]interface{}{
			"operation":   name,
			"duration_ms": duration.Milliseconds(),
		}).Debug("Operation completed")
	}
}
