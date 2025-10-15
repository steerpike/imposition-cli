package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/samdwyer/imposition-cli/internal/telemetry"
	"github.com/spf13/cobra"
)

// testTelemetryCmd is a debug command to test OpenTelemetry integration
var testTelemetryCmd = &cobra.Command{
	Use:   "test-telemetry",
	Short: "Test OpenTelemetry integration (debug command)",
	Long: `This is a debug command that tests the OpenTelemetry integration
by creating some sample spans and metrics to verify the otel-tui integration works.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		// Test span creation
		fmt.Println("Testing OpenTelemetry integration...")

		ctx, span := telemetry.StartOperation(ctx, "test.main_operation")
		defer telemetry.FinishOperation(span, nil)

		// Simulate some work with nested operations
		for i := 0; i < 3; i++ {
			ctx, childSpan := telemetry.StartOperation(ctx, fmt.Sprintf("test.sub_operation_%d", i))

			// Simulate work
			time.Sleep(100 * time.Millisecond)

			// Record some metrics
			telemetry.RecordMetric(ctx, "test.counter", float64(i+1), map[string]string{
				"operation": fmt.Sprintf("sub_operation_%d", i),
				"status":    "success",
			})

			telemetry.FinishOperation(childSpan, nil)
		}

		// Force flush traces to ensure they're sent
		fmt.Println("Flushing traces...")
		if err := telemetry.Shutdown(context.Background()); err != nil {
			fmt.Printf("Error flushing traces: %v\n", err)
		}

		fmt.Println("OpenTelemetry test completed. Check otel-tui for traces and metrics.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(testTelemetryCmd)
}
